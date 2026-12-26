<script setup>  
    import { onMounted, ref } from 'vue'
    import { Client } from '../../bindings/LudoLauncher/api';

    const captchaToken = ref("")
    const email = ref("")
    const password = ref("")

    onMounted(() => {
        turnstile.render(
            '#turnstile',
            {
                sitekey: "0x4AAAAAAExwiVw37ym7boq2",
                callback: function(token) {
                    captchaToken.value = token
                }
            }
        )
    })

   
</script>

<template>
    <div class="flex flex-col items-start">
        <UInput v-model="email"/>
        <UInput v-model="password" />

        <div id="turnstile"></div>
        <UButton @click="Client.Login(captchaToken.value ,email.value, password.value)" :disabled="!captchaToken">Login</UButton>
    </div>
</template>