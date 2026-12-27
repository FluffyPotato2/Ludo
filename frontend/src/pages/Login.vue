<script setup>  
    import { onMounted, reactive, ref} from 'vue'
    import { Client } from '../../bindings/LudoLauncher/api';
    import { Events } from '@wailsio/runtime';

    const currentState = ref("")

    const loginState = reactive({
        user: undefined,
        password: undefined,
        rememberMe: false,
        cfToken: undefined
    })

    const mfaState = reactive({
        code: undefined,
        mfaToken: undefined
    })

    async function onSubmit() {
        Client.Login(loginState.cfToken, loginState.user, loginState.password, loginState.rememberMe)
    }
    
    onMounted(() => {
        turnstile.render(
            '#turnstile',
            {
                sitekey: "0x4AAAAAAExwiVw37ym7boq2",
                callback: function(token) {
                    loginState.cfToken = token
                }
            }
        )
    })

   
</script>

<template>
     <div class="flex flex-col min-h-screen items-left justify-center gap-2 mx-10">
            <h1 class="text-4xl font-bold">Login into Ludo</h1>
        <UForm class="flex flex-col gap-2" :loginState="loginState" @submit="onSubmit">
            <UFormField label="Email or Username" name="user">
                <UInput class="w-1/2" v-model="loginState.user"/>
            </UFormField>
            <UFormField label="Password" name="password">
                <UInput class="w-1/2" v-model="loginState.password"/>
            </UFormField>

            <div id="turnstile"></div>
            <UCheckbox v-model="loginState.rememberMe" label="Remember me"/>
            <UButton class="w-1/2 justify-center text-white font-medium" type="submit">Login</UButton>
        </UForm>
    </div>

</template>