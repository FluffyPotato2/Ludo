<script setup>
import { computed } from 'vue';
import { Client } from '../../bindings/LudoLauncher/api';
import { useRouter } from 'vue-router';

    const props = defineProps({
        Id: Number,
        OwnerUser: String,
        Title: String,
        Description: String,
        VisitCount: Number,
        ActivePlayers: Number,
        ThumbnailUrl: String,
        AgeRating: String,
        Likes: Number,
        Dislikes: Number
    })
    const router = useRouter()

    async function placeSelected() {
        router.push({name: "place", params: { id: props.Id }})
    }


</script>

<template>
    <div class="flex flex-col" @click="placeSelected">
        <div class="overflow-hidden rounded-xl items-center">
            <img class="aspect-4/2.8 w-full object-cover" :src="props.ThumbnailUrl" alt="thumbnail">   
        </div>

         <div class="flex flex-row flex-shirk items-center justify-between">
            <p>{{ props.Title }}</p>
            <div class="flex flex-row items-center gap-1">
                <UIcon name="i-lucide-user-round"/>
                <p class="text-sm">{{ props.ActivePlayers }}</p>

                <UIcon name="i-lucide-thumbs-up" />
                <p class="text-sm">{{ props.Likes }}</p>
            </div>
        </div>
    </div>

</template>