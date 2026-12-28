import { createRouter, createMemoryHistory } from 'vue-router'
import Login from '../pages/Login.vue'
import Games from '../pages/Games.vue'
import PlaceView from '../pages/PlaceView.vue'
import TokenLogin from '../pages/TokenLogin.vue'

const routes = [
    { path: "/login", component: Login },
    {path: "/token-login", component: TokenLogin},
    { path: "/games", component: Games },
    { path: "/place/:id", name: "place", component: PlaceView },
]

export default createRouter({
    history: createMemoryHistory(),
    routes
})
