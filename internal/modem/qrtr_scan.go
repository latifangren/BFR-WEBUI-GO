//go:build (android || linux) && !nomodem

package modem

import (
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"bfr-webui-go/internal/logger"
)

const (
	MSG_GET_CELL_LOCATION = 0x0043
	MSG_GET_SIG_INFO      = 0x0051
)

// GetCellLocation queries baseband modem for serving and neighbor cell towers.
func (c *QRTRClient) GetCellLocation() (*CellScanResult, error) {
	result := &CellScanResult{
		Success:     true,
		CarrierAggr: make([]NearbyCellInfo, 0),
		Neighbors:   make([]NearbyCellInfo, 0),
		ScanTime:    time.Now().Format("15:04:05"),
	}

	var foundTLVs []string
	var primaryRSRP, primaryRSRQ, primarySINR, primaryRSSI float64

	// Query NAS 0x0043 (Get Cell Location Info)
	resp, err := c.Exchange(MSG_GET_CELL_LOCATION, nil)
	if err != nil {
		return nil, fmt.Errorf("QMI 0x0043 failed: %w", err)
	}

	if len(resp) >= 7 {
		data := resp[7:]
		off := 0
		for off+3 <= len(data) {
			tlvType := data[off]
			tlvLen := int(binary.LittleEndian.Uint16(data[off+1 : off+3]))
			off += 3
			if off+tlvLen > len(data) {
				break
			}
			val := data[off : off+tlvLen]
			off += tlvLen
			foundTLVs = append(foundTLVs, fmt.Sprintf("0x%02x (len=%d)", tlvType, tlvLen))

			switch tlvType {
			case 0x2A: // Primary Serving Band (4 bytes u32)
				if len(val) >= 4 {
					primaryBandNum := int(binary.LittleEndian.Uint32(val[0:4]))
					if result.ServingCell != nil && result.ServingCell.Band == 0 {
						result.ServingCell.Band = primaryBandNum
						result.ServingCell.BandName = fmt.Sprintf("B%d", primaryBandNum)
					}
				}
			case 0x26: // Secondary CA Band (2 bytes u16)
				if len(val) >= 2 {
					secBandNum := int(binary.LittleEndian.Uint16(val[0:2]))
					if secBandNum > 0 {
						_, secBandName := EarfcnToBand(uint32(secBandNum))
						if secBandNum < 100 {
							secBandName = fmt.Sprintf("B%d", secBandNum)
						}
						result.CarrierAggr = append(result.CarrierAggr, NearbyCellInfo{
							Type:        "lte",
							Role:        "scell",
							Band:        secBandNum,
							BandName:    secBandName,
							DistanceStr: "CA Secondary Band",
						})
					}
				}
			case 0x27: // Serving EARFCN (4 bytes u32)
				if len(val) >= 4 {
					servingEarfcn := binary.LittleEndian.Uint32(val[0:4])
					bNum, bName := EarfcnToBand(servingEarfcn)
					if result.ServingCell == nil {
						result.ServingCell = &NearbyCellInfo{
							Type:        "lte",
							Role:        "serving",
							EARFCN:      servingEarfcn,
							Band:        bNum,
							BandName:    bName,
							RSRP:        primaryRSRP,
							RSRQ:        primaryRSRQ,
							RSSI:        primaryRSSI,
							SINR:        primarySINR,
							DistanceStr: "Connected (Primary)",
						}
					} else {
						result.ServingCell.EARFCN = servingEarfcn
						result.ServingCell.Band = bNum
						result.ServingCell.BandName = bName
					}
				}
			case 0x13: // LTE Cell Information in Qualcomm NAS
				if len(val) >= 14 {
					tac := binary.LittleEndian.Uint16(val[1:3])
					cellID := binary.LittleEndian.Uint32(val[3:7])
					earfcn := uint32(binary.LittleEndian.Uint16(val[10:12]))
					pci := binary.LittleEndian.Uint16(val[12:14])
					if earfcn == 0 && result.ServingCell != nil && result.ServingCell.EARFCN > 0 {
						earfcn = result.ServingCell.EARFCN
					}
					bNum, bName := EarfcnToBand(earfcn)

					if result.ServingCell == nil {
						result.ServingCell = &NearbyCellInfo{
							Type:        "lte",
							Role:        "serving",
							CellID:      cellID,
							PCI:         pci,
							TAC:         tac,
							EARFCN:      earfcn,
							Band:        bNum,
							BandName:    bName,
							RSRP:        primaryRSRP,
							RSRQ:        primaryRSRQ,
							RSSI:        primaryRSSI,
							SINR:        primarySINR,
							DistanceStr: "Connected (Primary)",
						}
					} else {
						if cellID > 0 {
							result.ServingCell.CellID = cellID
						}
						if pci > 0 {
							result.ServingCell.PCI = pci
						}
						if tac > 0 {
							result.ServingCell.TAC = tac
						}
						if result.ServingCell.EARFCN == 0 && earfcn > 0 {
							result.ServingCell.EARFCN = earfcn
							result.ServingCell.Band = bNum
							result.ServingCell.BandName = bName
						}
					}

					// Neighbors inside TLV 0x13
					if len(val) >= 19 {
						neighborCount := int(val[18])
						pos := 19
						for n := 0; n < neighborCount && pos+10 <= len(val); n++ {
							nPci := binary.LittleEndian.Uint16(val[pos : pos+2])
							nRsrq := float64(int16(binary.LittleEndian.Uint16(val[pos+2:pos+4]))) / 10.0
							nRsrp := float64(int16(binary.LittleEndian.Uint16(val[pos+4:pos+6]))) / 10.0
							nRssi := float64(int16(binary.LittleEndian.Uint16(val[pos+6:pos+8]))) / 10.0
							pos += 10

							if nPci <= 503 && nPci != pci {
								result.Neighbors = append(result.Neighbors, NearbyCellInfo{
									Type:        "lte",
									Role:        "neighbor",
									PCI:         nPci,
									EARFCN:      earfcn,
									Band:        bNum,
									BandName:    bName,
									RSRP:        nRsrp,
									RSRQ:        nRsrq,
									RSSI:        nRssi,
									DistanceStr: "Neighbor Tower",
								})
							}
						}
					}
				}
			case 0x15: // LTE Serving Cell Information (12 bytes)
				if len(val) >= 12 {
					cellID := binary.LittleEndian.Uint32(val[0:4])
					pci := binary.LittleEndian.Uint16(val[4:6])
					tac := binary.LittleEndian.Uint16(val[6:8])
					earfcn := binary.LittleEndian.Uint32(val[8:12])
					bNum, bName := EarfcnToBand(earfcn)

					result.ServingCell = &NearbyCellInfo{
						Type:          "lte",
						Role:          "serving",
						CellID:        cellID,
						PCI:           pci,
						TAC:           tac,
						EARFCN:        earfcn,
						Band:          bNum,
						BandName:      bName,
						RSRP:          primaryRSRP,
						RSRQ:          primaryRSRQ,
						RSSI:          primaryRSSI,
						SINR:          primarySINR,
						TimingAdvance: -1,
						DistanceMeter: -1,
						DistanceStr:   "Connected (Primary)",
					}
				}
			case 0x16: // LTE Intra-frequency Neighbor Cells
				if len(val) >= 3 {
					count := int(binary.LittleEndian.Uint16(val[1:3]))
					pos := 3
					for j := 0; j < count && pos+8 <= len(val); j++ {
						pci := binary.LittleEndian.Uint16(val[pos : pos+2])
						rsrq := float64(int16(binary.LittleEndian.Uint16(val[pos+2:pos+4]))) / 10.0
						rsrp := float64(int16(binary.LittleEndian.Uint16(val[pos+4:pos+6]))) / 10.0
						rssi := float64(int16(binary.LittleEndian.Uint16(val[pos+6:pos+8]))) / 10.0
						pos += 8

						var earfcn uint32
						var bNum int
						var bName string
						if result.ServingCell != nil {
							earfcn = result.ServingCell.EARFCN
							bNum = result.ServingCell.Band
							bName = result.ServingCell.BandName
						}

						result.Neighbors = append(result.Neighbors, NearbyCellInfo{
							Type:          "lte",
							Role:          "neighbor",
							PCI:           pci,
							EARFCN:        earfcn,
							Band:          bNum,
							BandName:      bName,
							RSRP:          rsrp,
							RSRQ:          rsrq,
							RSSI:          rssi,
							TimingAdvance: -1,
							DistanceMeter: -1,
							DistanceStr:   "Intra-freq Tower",
						})
					}
				}
			case 0x17: // LTE Inter-frequency Neighbor Cells
				if len(val) >= 2 {
					freqCount := int(val[1])
					pos := 2
					for f := 0; f < freqCount && pos+5 <= len(val); f++ {
						earfcn := binary.LittleEndian.Uint32(val[pos : pos+4])
						cellCount := int(val[pos+4])
						pos += 5
						bNum, bName := EarfcnToBand(earfcn)
						for j := 0; j < cellCount && pos+8 <= len(val); j++ {
							pci := binary.LittleEndian.Uint16(val[pos : pos+2])
							rsrq := float64(int16(binary.LittleEndian.Uint16(val[pos+2:pos+4]))) / 10.0
							rsrp := float64(int16(binary.LittleEndian.Uint16(val[pos+4:pos+6]))) / 10.0
							rssi := float64(int16(binary.LittleEndian.Uint16(val[pos+6:pos+8]))) / 10.0
							pos += 8

							result.Neighbors = append(result.Neighbors, NearbyCellInfo{
								Type:          "lte",
								Role:          "neighbor",
								PCI:           pci,
								EARFCN:        earfcn,
								Band:          bNum,
								BandName:      bName,
								RSRP:          rsrp,
								RSRQ:          rsrq,
								RSSI:          rssi,
								TimingAdvance: -1,
								DistanceMeter: -1,
								DistanceStr:   "Inter-freq Tower",
							})
						}
					}
				}
			case 0x1A: // LTE SCell Information (Carrier Aggregation secondary cells)
				if len(val) >= 1 {
					sCount := int(val[0])
					pos := 1
					for s := 0; s < sCount && pos+13 <= len(val); s++ {
						earfcn := binary.LittleEndian.Uint32(val[pos+1 : pos+5])
						pci := binary.LittleEndian.Uint16(val[pos+5 : pos+7])
						rsrp := float64(int16(binary.LittleEndian.Uint16(val[pos+7:pos+9]))) / 10.0
						rsrq := float64(int16(binary.LittleEndian.Uint16(val[pos+9:pos+11]))) / 10.0
						rssi := float64(int16(binary.LittleEndian.Uint16(val[pos+11:pos+13]))) / 10.0
						pos += 13
						bNum, bName := EarfcnToBand(earfcn)

						result.CarrierAggr = append(result.CarrierAggr, NearbyCellInfo{
							Type:          "lte",
							Role:          "scell",
							PCI:           pci,
							EARFCN:        earfcn,
							Band:          bNum,
							BandName:      bName,
							RSRP:          rsrp,
							RSRQ:          rsrq,
							RSSI:          rssi,
							TimingAdvance: -1,
							DistanceMeter: -1,
							DistanceStr:   "CA Secondary (SCell)",
						})
					}
				}
			}
		}
	}

	total := len(result.Neighbors) + len(result.CarrierAggr)
	if result.ServingCell != nil {
		total++
	}
	result.TotalCells = total
	logger.Get().Infof("Modem", "QMI 0x0043 received TLVs: %v (totalCells=%d, serving=%v)", foundTLVs, result.TotalCells, result.ServingCell != nil)

	return result, nil
}

var (
	scanCacheMu    sync.Mutex
	cachedScanRes  *CellScanResult
	cachedScanAt   time.Time
	cachedScanSlot int = -1
)

// ScanNearbyCells performs dynamic cell tower discovery combining NetMonster dumpsys telemetry and baseband QRTR.
func ScanNearbyCells(simSlot int) (*CellScanResult, error) {
	scanCacheMu.Lock()
	if cachedScanRes != nil && cachedScanSlot == simSlot && time.Since(cachedScanAt) < 10*time.Second {
		defer scanCacheMu.Unlock()
		return cachedScanRes, nil
	}
	scanCacheMu.Unlock()

	// 1. Gather all towers from NetMonster dumpsys parser (instant, zero lockups, guaranteed detection)
	res := ScanCellsFromDumpsys(simSlot)

	// 2. If QRTR baseband is available, query baseband modem for cell lock status & hardware measurements
	if IsQRTRSupported() {
		client, err := NewQRTRClient()
		if err == nil {
			defer client.Close()
			if err := client.DiscoverAndConnect(NAS_SERVICE); err == nil {
				if simSlot >= 0 {
					_ = client.BindSim(simSlot)
				}
				// Correlate with current cell lock
				if isLocked, lockEarfcn, lockPci, _ := client.GetLTECellLock(); isLocked {
					if res.ServingCell != nil && res.ServingCell.EARFCN == lockEarfcn && res.ServingCell.PCI == lockPci {
						res.ServingCell.IsCurrentLock = true
					}
					for i := range res.Neighbors {
						if res.Neighbors[i].EARFCN == lockEarfcn && res.Neighbors[i].PCI == lockPci {
							res.Neighbors[i].IsCurrentLock = true
						}
					}
					for i := range res.CarrierAggr {
						if res.CarrierAggr[i].EARFCN == lockEarfcn && res.CarrierAggr[i].PCI == lockPci {
							res.CarrierAggr[i].IsCurrentLock = true
						}
					}
				}

				// Try QMI 0x0043 (Get Cell Location Info) if supported
				if qrtrRes, err := client.GetCellLocation(); err == nil && qrtrRes != nil {
					if qrtrRes.ServingCell != nil {
						if res.ServingCell == nil {
							res.ServingCell = qrtrRes.ServingCell
						} else {
							if qrtrRes.ServingCell.CellID > 0 {
								res.ServingCell.CellID = qrtrRes.ServingCell.CellID
							}
							if qrtrRes.ServingCell.TAC > 0 {
								res.ServingCell.TAC = qrtrRes.ServingCell.TAC
							}
							if qrtrRes.ServingCell.PCI > 0 {
								res.ServingCell.PCI = qrtrRes.ServingCell.PCI
							}
						}
					}
					if len(qrtrRes.Neighbors) > 0 {
						for _, qn := range qrtrRes.Neighbors {
							dup := false
							for i := range res.Neighbors {
								if res.Neighbors[i].PCI == qn.PCI && res.Neighbors[i].EARFCN == qn.EARFCN {
									dup = true
									if qn.RSRP != 0 {
										res.Neighbors[i].RSRP = qn.RSRP
									}
									break
								}
							}
							if !dup {
								res.Neighbors = append(res.Neighbors, qn)
							}
						}
					}
				}
			}
		}
	}

	total := 0
	if res.ServingCell != nil {
		total++
	}
	total += len(res.CarrierAggr) + len(res.Neighbors)
	res.TotalCells = total

	scanCacheMu.Lock()
	cachedScanRes = res
	cachedScanSlot = simSlot
	cachedScanAt = time.Now()
	scanCacheMu.Unlock()

	return res, nil
}

// GetCachedScanResult returns the most recent cell tower scan result if available.
func GetCachedScanResult() *CellScanResult {
	scanCacheMu.Lock()
	defer scanCacheMu.Unlock()
	return cachedScanRes
}
