<script setup>
    import { onMounted, reactive, ref } from 'vue';
    import Games from './pages/Games.vue';
    import Login from './pages/Login.vue';
    import TokenLogin from './pages/TokenLogin.vue';

    const state = reactive({
        LoggedIn: false,
        Account: {},
        
    })

    onMounted(() => {
        // get auth state and account
    })

</script>

<template>
    <Login />
</template>
