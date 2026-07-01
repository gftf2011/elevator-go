import http from 'k6/http';
import { check, group, sleep } from 'k6';

const BASE_URL    = __ENV.BASE_URL || 'http://host.docker.internal:8080/api/v1';
const PASTE_CONTENT = open('../testing/paste.txt.gz', 'b');

export const options = {
  scenarios: {
    upload: {
      executor:        'constant-arrival-rate',
      rate:            200,
      timeUnit:        '0.5s',
      duration:        '1m',
      preAllocatedVUs: 200,
      maxVUs:          500,
    },
  },
  thresholds: {
    'http_req_duration{name:create_upload_url}': ['p(95)<100'],
    'http_req_duration{name:post_content}':      ['p(95)<600'],
    'http_req_duration{name:finalize}':          ['p(95)<600'],
    http_req_failed:                             ['rate<0.01'],
  },
};

// k6's automatic multipart form uses Go map iteration (random order), which can
// place the 'file' field before 'key', causing MinIO to report "key is missing".
// Building the body manually guarantees the required field order: text fields
// first, 'file' last.
const BOUNDARY = 'k6s3formdata';

function asciiToBytes(str) {
  const bytes = new Uint8Array(str.length);
  for (let i = 0; i < str.length; i++) {
    bytes[i] = str.charCodeAt(i) & 0xff;
  }
  return bytes;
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

export function setup() {
  const headers = { 'Content-Type': 'application/json' };

  http.post(`${BASE_URL}/sign-up`, JSON.stringify({
    nickname: 'loadtest',
    email:    'load@test.com',
    password: 'Secret@123',
  }), { headers, responseCallback: http.expectedStatuses(200, 201, 400, 409) });

  const res = http.post(`${BASE_URL}/sign-in`, JSON.stringify({
    email:    'load@test.com',
    password: 'Secret@123',
  }), { headers });

  if (res.status !== 200) {
    throw new Error(`sign-in failed: ${res.status} — ${res.body}`);
  }

  return { token: res.json('token') };
}

export default function (data) {
  const authHeaders = {
    'Content-Type': 'application/json',
    Authorization:  `Bearer ${data.token}`,
  };

  let uploadUrl, uploadFields, code;

  group('create upload url', () => {
    const res = http.post(
      `${BASE_URL}/paste/create/upload-url`,
      JSON.stringify({ expiration_seconds: 900 }),
      { headers: authHeaders, tags: { name: 'create_upload_url' } },
    );
    check(res, { 'create_upload_url → 201': r => r.status === 201 });
    if (res.status !== 201) return;
    const body = res.json();
    uploadUrl    = body.upload_url;
    uploadFields = body.upload_fields;
    code         = body.code;
  });

  if (!uploadUrl || !uploadFields || !code) return;

  group('post content to s3', () => {
    const body = buildS3PostBody(JSON.parse(JSON.stringify(uploadFields)));
    const res = http.post(uploadUrl, body, {
      headers: { 'Content-Type': `multipart/form-data; boundary=${BOUNDARY}` },
      tags:    { name: 'post_content' },
    });
    check(res, { 'post_content → 2xx': r => r.status >= 200 && r.status < 300 });
    if (res.status < 200 || res.status >= 300) code = null;
  });

  if (!code) return;

  group('finalize paste', () => {
    const res = http.post(
      `${BASE_URL}/paste/create`,
      JSON.stringify({ code, expiration_type: 0, exposure: 0 }),
      { headers: authHeaders, tags: { name: 'finalize' } },
    );
    check(res, { 'finalize → 201': r => r.status === 201 });
  });

  sleep(1);
}
