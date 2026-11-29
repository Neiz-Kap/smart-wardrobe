const PUBLIC = ['/welcome', '/invite/']

export default defineNuxtRouteMiddleware(async (to) => {
  const isPublic = PUBLIC.some(p => to.path === p || (p.endsWith('/') && to.path.startsWith(p)))
  const session = useSession()
  const me = await session.ensure()
  if (session.offline.value) return
  if (!me && !isPublic) {
    return navigateTo('/welcome')
  }
  if (me && to.path === '/welcome') {
    return navigateTo('/')
  }
})
