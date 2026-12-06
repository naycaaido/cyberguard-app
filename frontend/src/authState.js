export async function loadUser(request) {
  try {
    return (await request('GET', '/auth/me')).data
  } catch (error) {
    if (error.status === 401) return null
    throw error
  }
}
