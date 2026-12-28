<script setup>
    import { useRoute, useRouter } from 'vue-router';
    import { Client } from '../../bindings/LudoLauncher/api';
    import { ref, watch} from 'vue';
    import Spinner from '../components/Spinner.vue';


    const router = useRouter()
    const route = useRoute()
    const place = ref({})
    const isLoading = ref(true)

    watch(
        () => route.params?.id,
        async (newId) => {
            if (!newId) return

            const response = await Client.GetPlace(parseInt(newId))
            const [data, statusCode] = response
            if (statusCode !== 200) return

            place.value = data
            loaded.value = true

            console.log(place.value)
        },
        { immediate: true }
    )

    async function play() {
        Client.JoinPlace(place.value.id)
    }

    async function back() {
        router.push("/games")
    }

</script>

<template>
    <Spinner v-if="isLoading.value"/>
    <div v-else-if="!isLoading.value">
        <div class="w-screen h-33vh">
            <img :src="place.thumbnail_url" :alt="place.title">
            <h1 class="font-medium">{{ place.title }}</h1>
        </div>
        <UButton @click="play">Play</UButton>
        <UButton @back="back">Back</UButton>
    </div>    
</template>