<script setup>
import { Layers } from '@lucide/vue'
const page = encodeURIComponent(new URL(import.meta.env.BASE_URL, location.origin).href)
const message = encodeURIComponent('Pick a daily challenge with me on DailyTribe.')
</script>
<template>
  <footer class="site-footer">
    <div class="shell">
      <div class="footer-columns">
        <div class="footer-brand-col">
          <a href="#/" class="brand"><Layers aria-hidden="true" />DailyTribe</a>
          <p>
            A personal journal for the goals you want to keep showing up for.
          </p>
        </div>

        <div>
          <h3>Product</h3>
          <a href="#/guide">How it works</a>
          <a href="#/tribes">Challenges</a>
          <a href="#/verify">Verification Center</a>
          <a href="#/organizations">For organizations</a>
        </div>

        <div>
          <h3>Legal &amp; Share</h3>
          <a href="#/privacy">Privacy Policy</a>
          <a href="#/terms">Terms &amp; Conditions</a>
          <a href="https://github.com/misterbrown3404/dailytribe" target="_blank" rel="noopener noreferrer">GitHub ↗</a>
          <a :href="'https://twitter.com/intent/tweet?text=' + message + '&amp;url=' + page" target="_blank" rel="noopener noreferrer">Share on X ↗</a>
        </div>
      </div>

      <div class="footer-base">
        <span>© 2026 DailyTribe</span>
        <span>Your journal stays on this device</span>
      </div>
    </div>
  </footer>
</template>
