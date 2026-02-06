import {ref} from 'vue'

const prefersDark = ref(false)
let colorSchemeQuery = null
let colorSchemeListener = null

export function initColorSchemeListener() {
  if (typeof window === 'undefined' || !window.matchMedia) {
    prefersDark.value = false
    return
  }

  colorSchemeQuery = window.matchMedia('(prefers-color-scheme: dark)')
  prefersDark.value = colorSchemeQuery.matches
  colorSchemeListener = (event) => {
    prefersDark.value = event.matches
  }

  if (colorSchemeQuery.addEventListener) {
    colorSchemeQuery.addEventListener('change', colorSchemeListener)
  } else if (colorSchemeQuery.addListener) {
    colorSchemeQuery.addListener(colorSchemeListener)
  }
}

export function cleanupColorSchemeListener() {
  if (!colorSchemeQuery || !colorSchemeListener) {
    return
  }

  if (colorSchemeQuery.removeEventListener) {
    colorSchemeQuery.removeEventListener('change', colorSchemeListener)
  } else if (colorSchemeQuery.removeListener) {
    colorSchemeQuery.removeListener(colorSchemeListener)
  }

  colorSchemeQuery = null
  colorSchemeListener = null
}

export {prefersDark}
