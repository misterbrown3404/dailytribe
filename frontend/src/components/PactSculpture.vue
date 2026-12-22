<script setup>
import { onMounted, onBeforeUnmount, ref } from 'vue'

const canvas = ref(null)
let dispose
onMounted(() => {
  const el = canvas.value
  const ctx = el.getContext('2d')
  if (!ctx) return
  const motion = matchMedia('(prefers-reduced-motion: reduce)')
  const rings = Array.from({length: 70}, (_, index) => {
    const u = index / 69
    const angle = u * Math.PI * 1.55
    return Array.from({length: 81}, (_, i) => {
      const t = i * Math.PI / 40
      const x = 1.08 * Math.cos(t), z = .41 * Math.sin(t)
      return [x * Math.cos(angle) - z * Math.sin(angle), (u - .5) * 1.95, x * Math.sin(angle) + z * Math.cos(angle)]
    })
  })
  const duration = 4200
  let frame, visible = false, start, elapsed = 0
  function paint(time) {
    const box = el.getBoundingClientRect()
    const ratio = Math.min(devicePixelRatio, 2)
    const w = Math.round(box.width * ratio), h = Math.round(box.height * ratio)
    if (el.width !== w || el.height !== h) { el.width = w; el.height = h }
    ctx.clearRect(0, 0, w, h)
    const scale = Math.min(w * .34, h * .36)
    if (start !== undefined) elapsed += Math.min(time - start, 60)
    start = time
    const progress = motion.matches ? 1 : Math.min(elapsed / duration, 1)
    const spin = .3 + (1 - (1 - progress) ** 2) * Math.PI * .85
    const a = Math.cos(spin), b = Math.sin(spin)
    rings.forEach((ring, i) => {
      ctx.beginPath()
      ring.forEach(([x,y,z], j) => {
        const side = x*a-z*b, height = y*.94+(x*b+z*a)*.34
        const px = w/2 + scale*(side*.92-height*.39)
        const py = h/2 - scale*(height*.92+side*.39)
        if (j === 0) ctx.moveTo(px,py)
        else ctx.lineTo(px,py)
      })
      ctx.fillStyle = '#102a23'
      ctx.fill()
      ctx.lineWidth = ratio*1.25
      ctx.strokeStyle = 'hsl('+(78-i*.27)+' 89% '+(51+i*.3)+'%)'
      ctx.stroke()
    })
  }
  function loop(time) {
    paint(time)
    if (elapsed < duration) frame = requestAnimationFrame(loop)
  }
  function refresh() {
    cancelAnimationFrame(frame)
    start = undefined
    if (visible && !document.hidden && !motion.matches && elapsed < duration) frame = requestAnimationFrame(loop)
    else paint(performance.now())
  }
  const size = new ResizeObserver(refresh)
  size.observe(el)
  const observer = new IntersectionObserver(([entry]) => { visible = entry.isIntersecting; refresh() })
  observer.observe(el)
  motion.addEventListener('change',refresh)
  document.addEventListener('visibilitychange',refresh)
  refresh()
  dispose = () => { cancelAnimationFrame(frame); size.disconnect(); observer.disconnect(); motion.removeEventListener('change',refresh); document.removeEventListener('visibilitychange',refresh) }
})
onBeforeUnmount(() => dispose?.())
</script>
<template><canvas ref="canvas" aria-hidden="true"></canvas></template>
