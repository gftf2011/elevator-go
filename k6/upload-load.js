import http from 'k6/http';
import { check, group, sleep } from 'k6';

const BASE_URL   = __ENV.BASE_URL || 'http://host.docker.internal:8080/api/v1';
const PASTE_CONTENT = open('../testing/paste.txt.gz', 'b');

export const options = {
  scenarios: {
    upload: {
      executor:        'constant-arrival-rate',
      rate:            200,
      timeUnit:        '0.5s',   // 200 iterations per 0.5s = 400/s
      duration:        '1m',
      preAllocatedVUs: 200,
      maxVUs:          600,
    },
  },
  thresholds: {
    'http_req_duration{name:create_upload_url}': ['p(95)<100'],
    'http_req_duration{name:put_content}':        ['p(95)<200'],
    'http_req_duration{name:finalize}':           ['p(95)<300'],
    http_req_failed:                              ['rate<0.01'],
  },
};

export function setup() {
  const headers = { 'Content-Type': 'application/json' };

  http.post(`${BASE_URL}/sign-up`, JSON.stringify({
    nickname: 'loadtest',
    email: 'load@test.com',
    password: 'Secret@123',
  }), { headers });

  const res = http.post(`${BASE_URL}/sign-in`, JSON.stringify({
    email: 'load@test.com',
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
    Authorization: `Bearer ${data.token}`,
  };

  let uploadUrl, code;

  group('create upload url', () => {
    const res = http.post(
      `${BASE_URL}/paste/create/upload-url`,
      JSON.stringify({ expiration_seconds: 900 }),
      { headers: authHeaders, tags: { name: 'create_upload_url' } },
    );
    check(res, { 'create_upload_url → 201': r => r.status === 201 });
    if (res.status !== 201) return;
    uploadUrl = res.json('upload_url');
    code = res.json('code');
  });

  if (!uploadUrl || !code) return;

  group('put content to s3', () => {
    const res = http.put(uploadUrl, PASTE_CONTENT, {
      headers: { 'Content-Type': 'text/plain', 'Content-Encoding': 'gzip' },
      tags: { name: 'put_content' },
    });
    check(res, { 'put_content → 200': r => r.status === 200 });
    if (res.status !== 200) code = null;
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
