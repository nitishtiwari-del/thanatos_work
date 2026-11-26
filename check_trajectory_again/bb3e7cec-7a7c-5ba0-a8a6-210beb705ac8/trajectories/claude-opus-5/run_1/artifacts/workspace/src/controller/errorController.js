import { omap } from '../openapi/serialize.js';

/**
 * The `/error` endpoint of the original stack.
 *
 * It is the page the container was told to dispatch to when a response is completed with
 * `sendError`. That dispatch never renders it — the authorization check on it runs with a
 * cleared security context — but the endpoint itself is still mapped, under every method, and a
 * request addressed to it directly is answered here. Without the attributes an error dispatch
 * would have set, the status it reports is 500 and the body carries no path.
 *
 * The error attributes are the ones the application configured: the exception, the message and
 * the binding errors are all excluded, which is why the message is empty.
 */
const REASON_PHRASES = new Map([
  [400, 'Bad Request'],
  [401, 'Unauthorized'],
  [403, 'Forbidden'],
  [404, 'Not Found'],
  [405, 'Method Not Allowed'],
  [406, 'Not Acceptable'],
  [415, 'Unsupported Media Type'],
  [422, 'Unprocessable Entity'],
  [500, 'Internal Server Error'],
]);

const DAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTHS = [
  'Jan',
  'Feb',
  'Mar',
  'Apr',
  'May',
  'Jun',
  'Jul',
  'Aug',
  'Sep',
  'Oct',
  'Nov',
  'Dec',
];

/** `java.util.Date#toString`, which is what the fallback error page prints. */
function dateToString(date) {
  const pad = (value) => String(value).padStart(2, '0');
  return (
    `${DAYS[date.getUTCDay()]} ${MONTHS[date.getUTCMonth()]} ${pad(date.getUTCDate())} ` +
    `${pad(date.getUTCHours())}:${pad(date.getUTCMinutes())}:${pad(date.getUTCSeconds())} ` +
    `UTC ${date.getUTCFullYear()}`
  );
}

function errorAttributes(status) {
  return omap([
    // A date, serialized the way the object mapper writes one.
    ['timestamp', new Date().toISOString().replace('Z', '+00:00')],
    ['status', status],
    ['error', REASON_PHRASES.get(status) ?? ''],
    ['message', ''],
  ]);
}

function htmlEscape(value) {
  return String(value)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

export function errorControllerRoutes() {
  const status = 500;
  return [
    {
      method: '*',
      pattern: '/error',
      produces: 'text/html',
      returns: 'string',
      invoke: () =>
        '<html><body><h1>Whitelabel Error Page</h1>' +
        '<p>This application has no explicit mapping for /error, so you are seeing this as a fallback.</p>' +
        `<div id='created'>${dateToString(new Date())}</div>` +
        `<div>There was an unexpected error (type=${htmlEscape(REASON_PHRASES.get(status))}, ` +
        `status=${status}).</div><div></div></body></html>`,
      status,
    },
    {
      method: '*',
      pattern: '/error',
      returns: 'json',
      invoke: () => errorAttributes(status),
      status,
    },
  ];
}
