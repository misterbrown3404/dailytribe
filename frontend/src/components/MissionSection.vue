<template>
  <section class="mission-section section" aria-labelledby="mission-title">
    <div class="mission-copy">
      <p class="eyebrow">The DailyTribe idea</p>
      <h2 id="mission-title">Big change is usually a small promise kept often.</h2>
      <p class="intro">DailyTribe gives that promise a shape. You name the action, choose the evidence that feels right, and decide who gets to be part of the story.</p>
      <div class="mission-principles">
        <article>
          <span>01</span>
          <div><h3>Make it yours.</h3><p>A goal can be a run, a draft, a call home, ten pages, or something only you would think to write down.</p></div>
        </article>
        <article>
          <span>02</span>
          <div><h3>Keep it honest.</h3><p>Use a link, a photo, or a sentence. The record should make sense to you before it makes sense to anyone else.</p></div>
        </article>
        <article>
          <span>03</span>
          <div><h3>Come back tomorrow.</h3><p>Progress has room for missed days. Your earlier notes stay there, ready to help you pick up the thread.</p></div>
        </article>
      </div>
    </div>
    <div class="mission-card" aria-label="Example DailyTribe pact" v-motion :initial="{ opacity: 0, scale: .94, rotate: -2 }" :visibleOnce="{ opacity: 1, scale: 1, rotate: 0 }" :transition="{ type: 'spring', stiffness: 75, damping: 17 }">
      <div class="mission-card-top"><small>Private pact · 07 check-ins</small><span class="mission-mark">DT</span></div>
      <p class="mission-quote">“Make space for the person I want to become.”</p>
      <div class="mission-lines"><span></span><span></span><span></span></div>
      <div class="mission-card-foot"><div><small>Today’s action</small><strong>Write for 20 minutes</strong></div><span class="mission-check">✓</span></div>
      <p class="mission-note">A small promise is still a promise.</p>
    </div>
  </section>
</template>
