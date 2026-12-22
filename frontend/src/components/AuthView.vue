<script setup>
import { computed, ref } from 'vue'

const props = defineProps({ mode: { type: String, default: 'register' } })
const emit = defineEmits(['authenticated'])
const isRegister = computed(() => props.mode === 'register')
const email = ref('')
const password = ref('')
const confirmation = ref('')
const terms = ref(false)
const visible = ref(false)
const error = ref('')
const submitted = ref(false)

function submit() {
  error.value = ''
  if (isRegister.value && password.value !== confirmation.value) {
    error.value = 'The passwords differ. Enter the same password in both fields.'
    return
  }
  if (isRegister.value && !terms.value) {
    error.value = 'Agree to the terms to create a local demo account.'
    return
  }
  submitted.value = true
  setTimeout(() => emit('authenticated', { mode: isRegister.value ? 'register' : 'login', name: email.value.split('@')[0] }), 450)
}
</script>

<template>
  <section class="account-layout" aria-labelledby="account-title">
    <div class="account-content">
      <nav class="account-modes" aria-label="Account access">
        <a href="#/register" :aria-current="isRegister ? 'page' : undefined">Sign up</a>
        <a href="#/login" :aria-current="!isRegister ? 'page' : undefined">Log in</a>
      </nav>
      <h1 id="account-title">{{ isRegister ? 'Create your account.' : 'Welcome back.' }}</h1>
      <p class="account-intro">{{ isRegister ? 'A calm place for the goals you want to keep showing up for.' : 'Return to your pacts and daily check-ins.' }}</p>
      <form @submit.prevent="submit">
        <label for="auth-email">Email address</label>
        <input id="auth-email" v-model="email" type="email" autocomplete="email" placeholder="you@example.com" required>
        <div class="account-label"><label for="auth-password">Password</label><button type="button" @click="visible = !visible">{{ visible ? 'Hide' : 'Show' }}</button></div>
        <input id="auth-password" v-model="password" :type="visible ? 'text' : 'password'" :autocomplete="isRegister ? 'new-password' : 'current-password'" required>
        <template v-if="isRegister">
          <label for="auth-confirm">Confirm password</label>
          <input id="auth-confirm" v-model="confirmation" :type="visible ? 'text' : 'password'" autocomplete="new-password" required>
          <label class="account-terms"><input v-model="terms" type="checkbox"><span>I agree to the <a href="#/terms">terms and conditions</a>.</span></label>
        </template>
        <p v-if="error" class="account-error" role="alert">{{ error }}</p>
        <p v-if="submitted" class="account-success" role="status">Demo account ready. Opening your workspace…</p>
        <button class="button dark account-submit" type="submit" :disabled="submitted">{{ submitted ? 'Opening…' : (isRegister ? 'Create account' : 'Log in') }} <span aria-hidden="true">→</span></button>
      </form>
      <p class="account-note">Frontend preview only. No account or password is sent anywhere.</p>
    </div>
  </section>
</template>
