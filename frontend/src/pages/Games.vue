<script setup>
    import { Client } from '../../bindings/LudoLauncher/api';
    import { onMounted, ref } from 'vue'
    import PlaceCard from '../components/PlaceCard.vue';

    const places = ref([])

    onMounted(async () => {
        const response = await Client.GetPlaces()
        if (response && response.places) {
            places.value = response.places
        }
    })


</script>

<template>
    <div class="flex flex-col m-5 py-5">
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
    </div>
</template>