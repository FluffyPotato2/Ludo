<script setup>
import { computed } from 'vue';
import { Client } from '../../bindings/LudoLauncher/api';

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

    async function placeSelected(id) {
        
    }


</script>

<template>
    <div class="flex flex-col">
        <div class="overflow-hidden rounded-xl items-center">
            <img class="h-30 w-96 object-cover" :src="props.ThumbnailUrl" alt="thumbnail">   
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