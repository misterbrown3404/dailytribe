<script setup>
import { Layers } from '@lucide/vue'
const page = encodeURIComponent(new URL(import.meta.env.BASE_URL, location.origin).href)
const message = encodeURIComponent('Pick a daily challenge with me on DailyTribe.')
</script>
<template>
<footer class="site-footer"><div class="shell">
<div class="footer-columns"><div><a href="#/" class="brand"><Layers aria-hidden="true"/>DailyTribe</a><p>A place for the things you want to show up for. Set your own goal, record the small steps, and bring a friend along if you like.</p></div>
<div><h3>Explore</h3><a href="#/guide">How it works</a><a href="#/tribes">Tribe directory</a><a href="#/pacts">My pacts</a></div>
<div><h3>Share DailyTribe</h3><a :href="'https://wa.me/?text='+message+'%20'+page" target="_blank" rel="noopener noreferrer">WhatsApp ↗</a><a :href="'https://twitter.com/intent/tweet?text='+message+'&amp;url='+page" target="_blank" rel="noopener noreferrer">X ↗</a><a :href="'https://www.linkedin.com/sharing/share-offsite/?url='+page" target="_blank" rel="noopener noreferrer">LinkedIn ↗</a></div>
<div><h3>Project</h3><a href="https://github.com/misterbrown3404/dailytribe" target="_blank" rel="noopener noreferrer">GitHub ↗</a></div></div>
<div class="footer-base">© 2026 DailyTribe</div></div></footer>
</template>
