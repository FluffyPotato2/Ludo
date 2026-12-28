<script setup>
    import { ref } from 'vue'
    import { Client } from '../../bindings/LudoLauncher/api';
    import { Application } from '@wailsio/runtime';
    import { Events } from '@wailsio/runtime';
    import { useRouter } from 'vue-router';
    import { KeyService } from '../../bindings/LudoLauncher/key';


    const sessionToken = ref("")
    const refreshToken = ref("")

    const router = useRouter()

    async function onLogin() {
        Client.SetTokens(sessionToken.value, refreshToken.value)
        KeyService.SaveTokens(sessionToken.value, refreshToken.value)

        router.push("/games")
    }

</script>

<template>
    <div class="flex flex-col min-h-screen items-left justify-center gap-2 mx-10">
        <h1 class="text-4xl font-bold">Login into Ludo</h1>
        
        <label for="sessionToken">Session Token</label>
        <UInput class="w-1/2" id="sessionToken" v-model="sessionToken"/>

        <label for="refreshToken">Refresh Token</label>
        <UInput class="w-1/2" id="refreshToken" v-model="refreshToken"/>

        <UButton @click="onLogin" class="w-1/2 justify-center text-white">Login</UButton>
    </div>
</template>