/**
 * Feature flags for BFR-WEBUI-GO build targets.
 * Set VITE_HAS_VENDOR_MODEM=false to exclude proprietary vendor modem tools.
 */
export const HAS_VENDOR_MODEM = import.meta.env.VITE_HAS_VENDOR_MODEM !== 'false'
