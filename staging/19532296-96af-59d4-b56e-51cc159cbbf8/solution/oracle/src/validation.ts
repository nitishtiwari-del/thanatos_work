// The Fastify-side validation layer. Fastify's AJV would stop at the first
// missing property and emit a Bad Request triple; this port reproduces the Joi
// behaviour instead: every detail message, in field order, joined with ', '.

function has (body: Record<string, unknown>, key: string): boolean {
  return Object.prototype.hasOwnProperty.call(body, key)
}

// Return the Joi detail messages in left-to-right field order. An empty list
// means the body validated.
export function validateCreateUser (body: Record<string, unknown>): string[] {
  const details: string[] = []

  if (!has(body, 'name')) {
    details.push('"name" is required')
  } else if (typeof body.name !== 'string' || body.name.length === 0) {
    details.push('"name" is not allowed to be empty')
  }

  if (!has(body, 'email')) {
    details.push('"email" is required')
  } else if (typeof body.email !== 'string' || body.email.indexOf('@') === -1) {
    details.push('"email" must be a valid email')
  }

  if (!has(body, 'password')) {
    details.push('"password" is required')
  } else if (typeof body.password !== 'string' || body.password.length < 8) {
    details.push('"password" length must be at least 8 characters long')
  }

  if (has(body, 'role') && body.role !== 'user' && body.role !== 'admin') {
    details.push('"role" must be one of [user, admin]')
  }

  return details
}
