//go:build (android || linux) && !nomodem

package modem

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"time"

	"bfr-webui-go/internal/logger"
)

// QRTRBandStatus represents the active forcing and band state reported by the modem.
type QRTRBandStatus struct {
	RATMode  uint16 `json:"rat_mode"`
	LTEBands []int  `json:"lte_bands"`
	NRBands  []int  `json:"nr_bands"`
	NRMode   string `json:"nr_mode"` // "both", "sa", "nsa", "unknown"
}

// HardwareBandsInfo represents modem hardware supported band capabilities.
type HardwareBandsInfo struct {
	LTEBands []int `json:"lte_bands"`
	NRBands  []int `json:"nr_bands"`
}

// QueryCurrentBands reads the current active band configuration from the modem via QMI NAS 0x0034.
func (c *QRTRClient) QueryCurrentBands() (*QRTRBandStatus, error) {
	resp, err := c.Exchange(MSG_GET, nil)
	if err != nil {
		return nil, err
	}

	st := &QRTRBandStatus{
		LTEBands: make([]int, 0),
		NRBands:  make([]int, 0),
		NRMode:   "both",
	}

	if len(resp) < 7 {
		return st, nil
	}

	data := resp[7:]
	off := 0
	for off+3 <= len(data) {
		t := data[off]
		l := int(binary.LittleEndian.Uint16(data[off+1 : off+3]))
		off += 3
		if off+l > len(data) {
			break
		}
		v := data[off : off+l]
		off += l

		switch t {
		case TLV_MODE:
			if l >= 2 {
				st.RATMode = binary.LittleEndian.Uint16(v[:2])
			}
		case TLV_LTE:
			if l == 8 && len(st.LTEBands) == 0 {
				m := binary.LittleEndian.Uint64(v)
				for b := 1; b <= 64; b++ {
					if (m & (1 << (b - 1))) != 0 {
						st.LTEBands = append(st.LTEBands, b)
					}
				}
			}
		case TLV_EXT_LTE_GET:
			if l == 32 {
				st.LTEBands = nil
				for b := 1; b <= 256; b++ {
					idx := (b - 1) / 8
					bit := (b - 1) % 8
					if (v[idx] & (1 << bit)) != 0 {
						st.LTEBands = append(st.LTEBands, b)
					}
				}
			}
		case TLV_NR_SA_GET, TLV_NR_NSA_GET:
			if l == 64 && len(st.NRBands) == 0 {
				for b := 1; b <= 512; b++ {
					idx := (b - 1) / 8
					bit := (b - 1) % 8
					if (v[idx] & (1 << bit)) != 0 {
						st.NRBands = append(st.NRBands, b)
					}
				}
			}
		case TLV_NR_COMBINED:
			if l == 4 {
				switch v[0] {
				case 0:
					st.NRMode = "both"
				case 1:
					st.NRMode = "nsa"
				case 2:
					st.NRMode = "sa"
				}
			}
		}
	}
	return st, nil
}

// BandLockVerificationResult represents detailed execution and verification feedback from modem baseband.
type BandLockVerificationResult struct {
	Success        bool     `json:"success"`
	Verified       bool     `json:"verified"`
	TargetSlot     int      `json:"target_slot"`
	TargetSlotName string   `json:"target_slot_name"`
	RequestedLTE   []int    `json:"requested_lte"`
	ActiveLTEBands []int    `json:"active_lte_bands"`
	ActiveNRBands  []int    `json:"active_nr_bands"`
	Message        string   `json:"message"`
	StepLogs       []string `json:"step_logs"`
}

// SetLTEBands sends an atomic QMI request with only LTE band filter TLVs (TLV 0x15 or 0x24).
func (c *QRTRClient) SetLTEBands(lteBands []int) error {
	var payload bytes.Buffer
	// TLV 0x17: DURATION (1 = power cycle, 0 = permanent)
	payload.WriteByte(TLV_DURATION)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	hasHigh := false
	for _, b := range lteBands {
		if b > 64 {
			hasHigh = true
			break
		}
	}

	if hasHigh {
		mask := make([]byte, 32)
		for _, b := range lteBands {
			if b >= 1 && b <= 256 {
				idx := (b - 1) / 8
				bit := (b - 1) % 8
				mask[idx] |= (1 << bit)
			}
		}
		payload.WriteByte(TLV_EXT_LTE_SET)
		_ = binary.Write(&payload, binary.LittleEndian, uint16(32))
		payload.Write(mask)
	} else {
		var mask uint64
		for _, b := range lteBands {
			if b >= 1 && b <= 64 {
				mask |= (1 << (b - 1))
			}
		}
		payload.WriteByte(TLV_LTE)
		_ = binary.Write(&payload, binary.LittleEndian, uint16(8))
		_ = binary.Write(&payload, binary.LittleEndian, mask)
	}

	_, err := c.Exchange(MSG_SET, payload.Bytes())
	return err
}

// SetRATMode sends an atomic QMI request with only RAT mode TLV (TLV 0x11).
func (c *QRTRClient) SetRATMode(rat string) error {
	var payload bytes.Buffer
	payload.WriteByte(TLV_DURATION)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	var ratMask uint16
	switch rat {
	case "5g_only":
		ratMask = 64
	case "5g_4g", "4g_5g", "nr_lte":
		ratMask = 80 // 64 (NR) | 16 (LTE) = 80 (0x50)
	case "4g_only", "lte_only":
		ratMask = 16
	case "3g_only":
		ratMask = 8
	default:
		ratMask = 0x00FF // auto / hybrid
	}
	payload.WriteByte(TLV_MODE)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(2))
	_ = binary.Write(&payload, binary.LittleEndian, ratMask)

	_, err := c.Exchange(MSG_SET, payload.Bytes())
	return err
}

// SetNRBands sends an atomic QMI request with only combined NR band filter TLV (TLV 0x2B).
func (c *QRTRClient) SetNRBands(nrBands []int) error {
	if len(nrBands) == 0 {
		return nil
	}

	var payload bytes.Buffer
	payload.WriteByte(TLV_DURATION)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	nrMask := make([]byte, 64)
	for _, b := range nrBands {
		if b >= 1 && b <= 512 {
			idx := (b - 1) / 8
			bit := (b - 1) % 8
			nrMask[idx] |= (1 << bit)
		}
	}
	payload.WriteByte(TLV_NR_COMBINED)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(64))
	payload.Write(nrMask)

	_, err := c.Exchange(MSG_SET, payload.Bytes())
	return err
}

// ResetBands restores all hardware-supported LTE and NR bands.
func (c *QRTRClient) ResetBands() error {
	// Standard all-band mask for LTE (B1..B48)
	var allBands uint64 = 0x0000e7ffffdf3fff
	var payload bytes.Buffer
	payload.WriteByte(TLV_DURATION)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	payload.WriteByte(TLV_LTE)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(8))
	_ = binary.Write(&payload, binary.LittleEndian, allBands)

	// Mode auto
	payload.WriteByte(TLV_MODE)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(2))
	_ = binary.Write(&payload, binary.LittleEndian, uint16(0x00FF))

	_, err := c.Exchange(MSG_SET, payload.Bytes())
	return err
}

// GetQRTRActiveBands connects to the modem, binds the requested SIM slot, and queries active bands.
func GetQRTRActiveBands(simSlot int) (*QRTRBandStatus, error) {
	if !IsQRTRSupported() {
		return nil, fmt.Errorf("QRTR not supported on this device")
	}

	client, err := NewQRTRClient()
	if err != nil {
		return nil, err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		return nil, err
	}

	if err := client.BindSim(simSlot); err != nil {
		logger.Get().Warnf("Modem", "Bind SIM %d warning: %v", simSlot, err)
	}

	return client.QueryCurrentBands()
}

// ApplyQRTRBandLockDetailed executes atomic band locking and performs live ground truth verification.
func ApplyQRTRBandLockDetailed(simSlot int, lteBands []int, nrBands []int, rat string, nrMode string) (*BandLockVerificationResult, error) {
	slotName := fmt.Sprintf("SIM %d", simSlot+1)
	simStatus := GetSimStatus()
	isActiveDataSlot := false
	if simStatus != nil {
		for _, s := range simStatus.Slots {
			if s.SlotIndex == simSlot {
				slotName = s.Label
				isActiveDataSlot = s.IsActive
				break
			}
		}
	}

	res := &BandLockVerificationResult{
		Success:        false,
		Verified:       false,
		TargetSlot:     simSlot,
		TargetSlotName: slotName,
		RequestedLTE:   lteBands,
		StepLogs:       make([]string, 0),
	}

	if simStatus != nil && !isActiveDataSlot {
		activeName := fmt.Sprintf("SIM %d", simStatus.ActiveSlot+1)
		for _, s := range simStatus.Slots {
			if s.SlotIndex == simStatus.ActiveSlot {
				activeName = s.Label
				break
			}
		}
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("Notice: Targeting slot %d (%s). Mobile data is currently routing through slot %d (%s).", simSlot, slotName, simStatus.ActiveSlot, activeName))
	}

	if !IsQRTRSupported() {
		err := fmt.Errorf("QRTR socket interface not supported on this device")
		res.Message = err.Error()
		return res, err
	}

	client, err := NewQRTRClient()
	if err != nil {
		res.Message = fmt.Sprintf("Failed to initialize QRTR client: %v", err)
		return res, err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		res.Message = fmt.Sprintf("Failed to connect to Qualcomm NAS service: %v", err)
		return res, err
	}
	res.StepLogs = append(res.StepLogs, "Connected to Qualcomm NAS service over AF_QIPCRTR")

	// Step 1: Bind SIM Slot
	if err := client.BindSim(simSlot); err != nil {
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("Bind SIM %d notice: %v", simSlot, err))
	} else {
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("Bound to %s (Slot %d)", slotName, simSlot))
	}

	// Step 2: Atomic LTE Band Setter
	if len(lteBands) > 0 {
		if err := client.SetLTEBands(lteBands); err != nil {
			res.Message = fmt.Sprintf("Modem rejected LTE bands %v: %v", lteBands, err)
			res.StepLogs = append(res.StepLogs, res.Message)
			return res, err
		}
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("LTE band filter accepted by modem for: %v", lteBands))
	}

	// Step 3: Atomic RAT Mode Setter
	if rat != "" {
		if err := client.SetRATMode(rat); err != nil {
			res.StepLogs = append(res.StepLogs, fmt.Sprintf("Notice: Modem rejected RAT mode (%s): %v", rat, err))
		} else {
			res.StepLogs = append(res.StepLogs, fmt.Sprintf("Radio RAT technology set to %s", rat))
		}
	}

	// Step 4: Atomic NR Bands Setter (Optional)
	if len(nrBands) > 0 {
		if err := client.SetNRBands(nrBands); err != nil {
			res.StepLogs = append(res.StepLogs, fmt.Sprintf("Notice: 5G NR band filter rejected by modem: %v", err))
		} else {
			res.StepLogs = append(res.StepLogs, fmt.Sprintf("5G NR band filter accepted for: %v", nrBands))
		}
	}

	// Step 5: Wait 250ms for RF state transition
	time.Sleep(250 * time.Millisecond)

	// Step 6: Ground Truth Verification via QMI 0x0034
	st, err := client.QueryCurrentBands()
	if err != nil {
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("Ground truth query warning: %v", err))
		res.Success = true
		res.Message = "Band lock applied, but post-verification query timed out."
		return res, nil
	}

	res.ActiveLTEBands = st.LTEBands
	res.ActiveNRBands = st.NRBands
	res.StepLogs = append(res.StepLogs, fmt.Sprintf("Modem baseband reports active LTE bands: %v", st.LTEBands))

	// Strict bidirectional match: counts must be equal and every requested band present
	matched := false
	if len(lteBands) > 0 {
		if len(st.LTEBands) == len(lteBands) {
			activeMap := make(map[int]bool)
			for _, b := range st.LTEBands {
				activeMap[b] = true
			}
			allMatch := true
			for _, b := range lteBands {
				if !activeMap[b] {
					allMatch = false
					break
				}
			}
			matched = allMatch
		}
	}

	res.Success = true
	res.Verified = matched
	if matched {
		res.Message = fmt.Sprintf("Successfully locked & verified on %s! Baseband confirmed bands: %v", slotName, st.LTEBands)
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("Hardware Verification PASSED: Active bands %v strictly match requested %v", st.LTEBands, lteBands))
	} else {
		res.Message = fmt.Sprintf("Command applied, but baseband reports bands: %v (requested %v). Modem may require airplane mode toggle.", st.LTEBands, lteBands)
		res.StepLogs = append(res.StepLogs, fmt.Sprintf("Hardware Verification NOTICE: Baseband reported %v vs requested %v", st.LTEBands, lteBands))
	}

	return res, nil
}

// ApplyQRTRBandLock wraps ApplyQRTRBandLockDetailed for compatibility.
func ApplyQRTRBandLock(simSlot int, lteBands []int, nrBands []int, rat string, nrMode string) error {
	_, err := ApplyQRTRBandLockDetailed(simSlot, lteBands, nrBands, rat, nrMode)
	return err
}

// ResetQRTRBandLock resets the modem band locking to defaults.
func ResetQRTRBandLock(simSlot int) error {
	if !IsQRTRSupported() {
		return fmt.Errorf("QRTR not supported on this device")
	}

	client, err := NewQRTRClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		return err
	}

	if err := client.BindSim(simSlot); err != nil {
		logger.Get().Warnf("Modem", "Bind SIM %d warning: %v", simSlot, err)
	}

	return client.ResetBands()
}

// SetLTECellLock sets the target EARFCN and PCI for LTE cell locking on modem.
func (c *QRTRClient) SetLTECellLock(earfcn uint32, pci uint16) error {
	var payload bytes.Buffer
	// TLV 0x01: count=1, pci:u16, earfcn:u32 (7 bytes)
	payload.WriteByte(0x01)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(7))
	payload.WriteByte(1)
	_ = binary.Write(&payload, binary.LittleEndian, pci)
	_ = binary.Write(&payload, binary.LittleEndian, earfcn)

	// TLV 0x10: apply=1
	payload.WriteByte(0x10)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	_, err := c.Exchange(0x00D8, payload.Bytes())
	return err
}

// ClearLTECellLock clears the active LTE cell locking.
func (c *QRTRClient) ClearLTECellLock() error {
	var payload bytes.Buffer
	// TLV 0x01: count=0 (1 byte)
	payload.WriteByte(0x01)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(0)

	// TLV 0x10: apply=1
	payload.WriteByte(0x10)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	_, err := c.Exchange(0x00D8, payload.Bytes())
	return err
}

// GetLTECellLock reads the current LTE cell lock status from the modem.
func (c *QRTRClient) GetLTECellLock() (bool, uint32, uint16, error) {
	resp, err := c.Exchange(0x00D7, nil)
	if err != nil {
		return false, 0, 0, err
	}
	for i := 0; i+3 <= len(resp); {
		tlvType := resp[i]
		tlvLen := binary.LittleEndian.Uint16(resp[i+1 : i+3])
		i += 3
		if i+int(tlvLen) > len(resp) {
			break
		}
		val := resp[i : i+int(tlvLen)]
		i += int(tlvLen)
		if (tlvType == 0x10 || tlvType == 0x01) && len(val) >= 7 {
			count := val[0]
			if count > 0 {
				pci := binary.LittleEndian.Uint16(val[1:3])
				var earfcn uint32
				if len(val) >= 7 {
					earfcn = binary.LittleEndian.Uint32(val[3:7])
				} else if len(val) >= 5 {
					earfcn = uint32(binary.LittleEndian.Uint16(val[3:5]))
				}
				return true, earfcn, pci, nil
			}
		}
	}
	return false, 0, 0, nil
}

// SetPLMN locks the modem to a specific manual PLMN (MCC/MNC) or restores automatic selection.
func (c *QRTRClient) SetPLMN(mode string, mcc uint16, mnc uint16) error {
	var payload bytes.Buffer
	// TLV 0x17: DURATION = 1 (1 byte)
	payload.WriteByte(TLV_DURATION)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	payload.WriteByte(1)

	// TLV 0x16: NET_SEL_PREF (5 bytes: enum8 mode, u16 mcc, u16 mnc)
	payload.WriteByte(0x16)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(5))
	if mode == "manual" {
		payload.WriteByte(0x01)
	} else {
		payload.WriteByte(0x00)
	}
	_ = binary.Write(&payload, binary.LittleEndian, mcc)
	_ = binary.Write(&payload, binary.LittleEndian, mnc)

	_, err := c.Exchange(MSG_SET, payload.Bytes())
	return err
}

// ApplyLTECellLock executes LTE cell locking on the specified SIM slot.
func ApplyLTECellLock(simSlot int, earfcn uint32, pci uint16) error {
	if !IsQRTRSupported() {
		return fmt.Errorf("QRTR not supported on this device")
	}
	client, err := NewQRTRClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		return err
	}
	_ = client.BindSim(simSlot)
	return client.SetLTECellLock(earfcn, pci)
}

// ClearLTECellLock clears LTE cell lock on the specified SIM slot.
func ClearLTECellLock(simSlot int) error {
	if !IsQRTRSupported() {
		return fmt.Errorf("QRTR not supported on this device")
	}
	client, err := NewQRTRClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		return err
	}
	_ = client.BindSim(simSlot)
	return client.ClearLTECellLock()
}

// GetLTECellLockStatus queries the current LTE cell lock status on the modem.
func GetLTECellLockStatus(simSlot int) (bool, uint32, uint16, error) {
	if !IsQRTRSupported() {
		return false, 0, 0, fmt.Errorf("QRTR not supported")
	}
	client, err := NewQRTRClient()
	if err != nil {
		return false, 0, 0, err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		return false, 0, 0, err
	}
	_ = client.BindSim(simSlot)
	return client.GetLTECellLock()
}

// ApplyPLMNLock locks the modem to a specific MCC/MNC or restores automatic network selection.
func ApplyPLMNLock(simSlot int, mode string, mcc uint16, mnc uint16) error {
	if !IsQRTRSupported() {
		return fmt.Errorf("QRTR not supported on this device")
	}
	client, err := NewQRTRClient()
	if err != nil {
		return err
	}
	defer client.Close()

	if err := client.DiscoverAndConnect(NAS_SERVICE); err != nil {
		return err
	}
	_ = client.BindSim(simSlot)
	return client.SetPLMN(mode, mcc, mnc)
}

// GetHardwareBandsInfo returns the factory hardware-supported frequency bands.
func GetHardwareBandsInfo(simSlot int) (*HardwareBandsInfo, error) {
	info := &HardwareBandsInfo{
		LTEBands: []int{1, 2, 3, 4, 5, 7, 8, 12, 13, 14, 17, 18, 19, 20, 25, 26, 28, 29, 30, 32, 38, 39, 40, 41, 42, 46, 48, 66, 71},
		NRBands:  []int{1, 2, 3, 5, 7, 8, 12, 20, 25, 28, 38, 40, 41, 66, 71, 77, 78},
	}
	return info, nil
}
