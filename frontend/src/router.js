import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from './stores/auth'
import { roleHome } from './api'

const routes = [
  { path: '/', redirect: '/login' },
  { path: '/login', name: 'login', component: () => import('./views/LoginView.vue'), meta: { guest: true } },
  { path: '/register', name: 'register', component: () => import('./views/RegisterView.vue'), meta: { guest: true } },
  {
    path: '/organizer',
    component: () => import('./views/organizer/OrganizerLayout.vue'),
    meta: { role: 'organizer' },
    children: [
      { path: '', name: 'organizer-home', component: () => import('./views/organizer/OrganizerHome.vue') },
      { path: 'create', name: 'organizer-create', component: () => import('./views/organizer/CreateCoinvest.vue') },
      { path: 'archive', name: 'organizer-archive', component: () => import('./views/organizer/OrganizerArchive.vue') },
      { path: 'profile', name: 'organizer-profile', component: () => import('./views/ProfileView.vue') },
      { path: 'coinvest/:id', name: 'organizer-detail', component: () => import('./views/organizer/OrganizerDetail.vue') },
    ],
  },
  {
    path: '/investor',
    component: () => import('./views/investor/InvestorLayout.vue'),
    meta: { role: 'investor' },
    children: [
      { path: '', name: 'investor-home', component: () => import('./views/investor/InvestorHome.vue') },
      { path: 'mine', name: 'investor-mine', component: () => import('./views/investor/MyContributions.vue') },
      { path: 'payouts', name: 'investor-payouts', component: () => import('./views/investor/MyPayouts.vue') },
      { path: 'profile', name: 'investor-profile', component: () => import('./views/ProfileView.vue') },
      { path: 'coinvest/:id', name: 'investor-detail', component: () => import('./views/investor/InvestorDetail.vue') },
    ],
  },
  {
    path: '/club',
    component: () => import('./views/club/ClubLayout.vue'),
    meta: { role: 'club' },
    children: [
      { path: '', name: 'club-home', component: () => import('./views/club/ClubQueue.vue') },
      { path: 'active', name: 'club-active', component: () => import('./views/club/ClubActive.vue') },
      { path: 'done', name: 'club-done', component: () => import('./views/club/ClubDone.vue') },
      { path: 'payouts', name: 'club-payouts', component: () => import('./views/club/ClubPayouts.vue') },
      { path: 'coinvest/:id', name: 'club-detail', component: () => import('./views/club/ClubDetail.vue') },
      { path: 'members', name: 'club-members', component: () => import('./views/club/ClubMembers.vue') },
    ],
  },
  {
    path: '/admin',
    component: () => import('./views/admin/AdminLayout.vue'),
    meta: { role: 'admin' },
    children: [
      { path: '', redirect: '/admin/users' },
      { path: 'users', name: 'admin-users', component: () => import('./views/admin/AdminUsers.vue') },
      { path: 'lots', name: 'admin-lots', component: () => import('./views/admin/AdminLots.vue') },
      { path: 'documents', name: 'admin-documents', component: () => import('./views/admin/AdminRequiredDocs.vue') },
      { path: 'audit', name: 'admin-audit', component: () => import('./views/admin/AdminAudit.vue') },
    ],
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.guest) {
    if (auth.isAuthenticated) {
      return roleHome(auth.role)
    }
    return true
  }
  if (to.meta.role) {
    if (!auth.isAuthenticated) return '/login'
    if (auth.role !== to.meta.role) return roleHome(auth.role)
  }
  return true
})

export default router
