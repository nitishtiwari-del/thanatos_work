/** The token pair returned by signin, signup and refresh, in serialization order. */
export function authResponseDTO(accessToken, refreshToken, tokenType, expiresIn) {
  return { accessToken, refreshToken, tokenType, expiresIn };
}
