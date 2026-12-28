<script setup>
    import { onMounted, reactive, ref } from 'vue';
    import { RouterView, useRouter } from 'vue-router'
    import Games from './pages/Games.vue';
    import Login from './pages/Login.vue';
    import TokenLogin from './pages/TokenLogin.vue';

   const router = useRouter()
   router.push("/token-login")
</script>

<template>
    <UApp>
        <RouterView />
    </UApp>
</template>
