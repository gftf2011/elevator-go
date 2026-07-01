import http from 'k6/http';
import { check, group, sleep } from 'k6';

// Download load test.
// setup() uploads PASTE_POOL_SIZE pastes so VUs always have real content to fetch.
// After the first cache miss per code, Redis serves all subsequent reads.

const BASE_URL      = __ENV.BASE_URL || 'http://host.docker.internal:8080/api/v1';
const PASTE_CONTENT = open('../testing/paste.txt.gz', 'b');
const PASTE_POOL_SIZE = 20;

// Same manual multipart builder as upload-load.js — Go map iteration is random
// so k6's automatic form encoding drops the 'key' field ~75% of the time.
const BOUNDARY = 'k6s3formdata';

function asciiToBytes(str) {
  const b = new Uint8Array(str.length);
  for (let i = 0; i < str.length; i++) b[i] = str.charCodeAt(i) & 0xff;
  return b;
}

function buildS3PostBody(fields) {
  const fieldOrder = [
    'key', 'policy',
    'X-Amz-Algorithm', 'X-Amz-Credential', 'X-Amz-Date', 'X-Amz-Signature',
  ];
  let textPart = '';
  for (const name of fieldOrder) {
    textPart += `--${BOUNDARY}\r\nContent-Disposition: form-data; name="${name}"\r\n\r\n${fields[name]}\r\n`;
  }
  textPart += `--${BOUNDARY}\r\nContent-Disposition: form-data; name="file"; filename="content.gz"\r\nContent-Type: application/octet-stream\r\n\r\n`;
  const closing = `\r\n--${BOUNDARY}--\r\n`;

  const textBytes    = asciiToBytes(textPart);
  const fileBytes    = new Uint8Array(PASTE_CONTENT);
  const closingBytes = asciiToBytes(closing);

  const buf = new Uint8Array(textBytes.byteLength + fileBytes.byteLength + closingBytes.byteLength);
  buf.set(textBytes,    0);
  buf.set(fileBytes,    textBytes.byteLength);
  buf.set(closingBytes, textBytes.byteLength + fileBytes.byteLength);
  return buf.buffer;
}

export const options = {
  scenarios: {
    download: {
      executor:        'constant-arrival-rate',
      rate:            200,
      timeUnit:        '0.2s',
      duration:        '1m',
      preAllocatedVUs: 200,
      maxVUs:          600,
    },
  },
  thresholds: {
    'http_req_duration{name:get_paste}':      ['p(95)<300'],
    'http_req_duration{name:fetch_content}':  ['p(95)<100'],
    http_req_failed:                          ['rate<0.01'],
  },
};

function signIn(email, nickname) {
  const headers = { 'Content-Type': 'application/json' };
  http.post(`${BASE_URL}/sign-up`, JSON.stringify({ nickname, email, password: 'Secret@123' }), {
    headers,
    responseCallback: http.expectedStatuses(200, 201, 400, 409),
  });
  const res = http.post(`${BASE_URL}/sign-in`, JSON.stringify({ email, password: 'Secret@123' }), { headers });
  if (res.status !== 200) throw new Error(`sign-in failed: ${res.status} — ${res.body}`);
  return res.json().token;
}

function uploadPaste(token) {
  const authHeaders = { 'Content-Type': 'application/json', Authorization: `Bearer ${token}` };

  const urlRes = http.post(
    `${BASE_URL}/paste/create/upload-url`,
    JSON.stringify({ expiration_seconds: 900 }),
    { headers: authHeaders },
  );
  if (urlRes.status !== 201) return null;

  const b        = urlRes.json();
  const uploadUrl  = b.upload_url;
  const uploadFields = JSON.parse(JSON.stringify(b.upload_fields));
  const code       = b.code;

  const postRes = http.post(uploadUrl, buildS3PostBody(uploadFields), {
    headers: { 'Content-Type': `multipart/form-data; boundary=${BOUNDARY}` },
  });
  if (postRes.status < 200 || postRes.status >= 300) return null;

  const finalRes = http.post(
    `${BASE_URL}/paste/create`,
    JSON.stringify({ code, expiration_type: 0, exposure: 0 }),
    { headers: authHeaders },
  );
  if (finalRes.status !== 201) return null;

  return code;
}

export function setup() {
  const token = signIn('dl-load@test.com', 'dlloadtest');

  const codes = [];
  for (let i = 0; i < PASTE_POOL_SIZE; i++) {
    const code = uploadPaste(token);
    if (code) codes.push(code);
  }

  if (codes.length === 0) {
    throw new Error('setup failed: could not create any pastes');
  }

  return { token, codes };
}

export default function (data) {
  const code = data.codes[Math.floor(Math.random() * data.codes.length)];
  const authHeaders = {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${data.token}`,
  };

  let downloadUrl;

  group('get paste metadata', () => {
    const res = http.get(`${BASE_URL}/paste/${code}`, {
      headers: authHeaders,
      tags: { name: 'get_paste' },
    });
    check(res, { 'get_paste → 200': r => r.status === 200 });
    if (res.status !== 200) return;
    downloadUrl = res.json().download_url;
  });

  if (!downloadUrl) return;

  group('fetch content from s3', () => {
    const res = http.get(downloadUrl, { tags: { name: 'fetch_content' } });
    check(res, { 'fetch_content → 200': r => r.status === 200 });
  });

  sleep(0.5);
}
