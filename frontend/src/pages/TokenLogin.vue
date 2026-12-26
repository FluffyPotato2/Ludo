<script setup>
    import { ref } from 'vue'
import { Client } from '../../bindings/LudoLauncher/api';

    const sessionToken = ref("")
    const refreshToken = ref("")

    async function onLogin() {
        console.log(sessionToken.value)
        Client.SetTokens(sessionToken.value, refreshToken.value)
    }

</script>

<template>
    <div class="flex flex-col items-start">
        <label for="sessionToken"></label>
        <UInput id="sessionToken" v-model="sessionToken"/>

        <label for="refreshToken"></label>
        <UInput id="refreshToken" v-model="refreshToken"/>

        <UButton @click="onLogin">Login</UButton>
    </div>
</template>