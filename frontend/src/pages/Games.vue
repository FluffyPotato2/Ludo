<script setup>
    import { Client } from '../../bindings/LudoLauncher/api';
    import { onMounted, ref, useTemplateRef} from 'vue'
    import PlaceCard from '../components/PlaceCard.vue';

    const places = ref([])
    const offset = ref(0)

    const isLoading = ref(false)
    const hasMore = ref(true)

    const canLazyLoad = ref(true)
    const toManyRequests = ref(false)

    onMounted(async () => {
        const response = await Client.GetPlaces("most_played", 20, 0)
        const [data, statusCode] = response
        if (data && data.places) {
            places.value = data.places
        }
        offset.value += 20
    })

    async function lazyLoad(e) {
        const {target} = e

        if (isLoading.value || !hasMore.value || !canLazyLoad.value) return
        const nearBottom = target.scrollTop + target.clientHeight >= target.scrollHeight - 500

        if (nearBottom) {
            isLoading.value = true
            try {
                const response = await Client.GetPlaces("most_played", 12, offset.value)
                const [data, statusCode] = response

                if (statusCode !== 200) {
                    canLazyLoad.value = false
                } else if (data?.places?.length) {
                    places.value.push(...data.places)
                    offset.value += 12
                } else {

                    hasMore.value = false
                }
            } finally {
                isLoading.value = false
            }
        }
        
    }

    async function tryAgain() {
        const response = await Client.GetPlaces("most_played", 12, offset.value)
        const [data, statusCode] = response

        if (statusCode === 200 && data && data.places) {
            places.value.push(...data.places)
            offset.value += 12

            canLazyLoad.value = true
        }
    }

</script>

<template>
    <div class="flex flex-col h-dvh overflow-y-auto p-5" @scroll="lazyLoad">
        <p class="text-xl font-bold">More Games</p>
        <div class="grid grid-cols-4 gap-4">
            <PlaceCard 
            v-for="place in places"
            :key="place.id"
            :Id="place.id"
            :Title="place.title"
            :ThumbnailUrl="place.thumbnail_url"
            :Likes="place.review.up"
            :Dislikes="place.review.down"
            :ActivePlayers="place.active_players"
        />
        </div>

        <UButton class="justify-center text-white" v-if="!canLazyLoad.value" @click="tryAgain">Try Again</UButton>
    </div>
</template>