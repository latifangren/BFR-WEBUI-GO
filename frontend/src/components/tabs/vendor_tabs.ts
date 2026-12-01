import type { Component } from 'svelte'

import TabQualcomm from './qualcomm/TabQualcomm.svelte'
import TabSamsung from './samsung/TabSamsung.svelte'
import TabShannon from './shannon/TabShannon.svelte'

// Vite replaces this environment value at build time, allowing Rollup to drop
// the vendor components entirely from the no-modem bundle.
const hasVendorModem = import.meta.env.VITE_HAS_VENDOR_MODEM !== 'false'

export const VENDOR_TABS: Record<string, Component> = hasVendorModem
  ? {
      qualcomm: TabQualcomm,
      samsung: TabSamsung,
      shannon: TabShannon,
    }
  : {}
