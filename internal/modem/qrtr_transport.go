//go:build (android || linux) && !nomodem

package modem

import (
	"encoding/binary"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

// QRTRClient handles QMI transactions over Qualcomm QRTR transport.
type QRTRClient struct {
	fd   int
	txid uint16
	dest SockaddrQRTR
}

const (
	SYS_PPOLL = 73
	POLLIN    = 0x0001
)

type pollFd struct {
	fd      int32
	events  int16
	revents int16
}

func pollRead(fd int, timeoutMs int) (bool, error) {
	pfd := pollFd{
		fd:     int32(fd),
		events: POLLIN,
	}
	ts := syscall.Timespec{
		Sec:  int64(timeoutMs / 1000),
		Nsec: int64((timeoutMs % 1000) * 1000000),
	}
	r, _, errSys := syscall.RawSyscall6(
		SYS_PPOLL,
		uintptr(unsafe.Pointer(&pfd)),
		1,
		uintptr(unsafe.Pointer(&ts)),
		0,
		0,
		0,
	)
	if errSys != 0 {
		if errSys == syscall.EINTR {
			return false, nil
		}
		return false, errSys
	}
	return r > 0 && (pfd.revents&POLLIN) != 0, nil
}

func pollWrite(fd int, timeoutMs int) (bool, error) {
	pfd := pollFd{
		fd:     int32(fd),
		events: 0x0004, // POLLOUT
	}
	ts := syscall.Timespec{
		Sec:  int64(timeoutMs / 1000),
		Nsec: int64((timeoutMs % 1000) * 1000000),
	}
	r, _, errSys := syscall.RawSyscall6(
		SYS_PPOLL,
		uintptr(unsafe.Pointer(&pfd)),
		1,
		uintptr(unsafe.Pointer(&ts)),
		0,
		0,
		0,
	)
	if errSys != 0 {
		if errSys == syscall.EINTR {
			return false, nil
		}
		return false, errSys
	}
	return r > 0 && (pfd.revents&0x0004) != 0, nil
}

// NewQRTRClient creates a new QRTR socket client in non-blocking mode.
func NewQRTRClient() (*QRTRClient, error) {
	fd, err := syscall.Socket(AF_QIPCRTR, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return nil, fmt.Errorf("socket(AF_QIPCRTR) failed: %w", err)
	}
	_ = syscall.SetNonblock(fd, true)
	return &QRTRClient{fd: fd, txid: 1}, nil
}

// Close terminates the QRTR socket.
func (c *QRTRClient) Close() {
	if c.fd >= 0 {
		_ = syscall.Close(c.fd)
		c.fd = -1
	}
}

// DiscoverAndConnect performs dynamic QRTR service discovery and connects the socket to the server endpoint.
func (c *QRTRClient) DiscoverAndConnect(service uint32) error {
	var pkt [20]byte
	binary.LittleEndian.PutUint32(pkt[0:4], QRTR_TYPE_NEW_LOOKUP)
	binary.LittleEndian.PutUint32(pkt[4:8], service)
	binary.LittleEndian.PutUint32(pkt[8:12], 1) // instance 1

	ctrlDest := SockaddrQRTR{Family: AF_QIPCRTR, Node: 1, Port: QRTR_PORT_CTRL}
	_, _, errSys := syscall.RawSyscall6(
		syscall.SYS_SENDTO,
		uintptr(c.fd),
		uintptr(unsafe.Pointer(&pkt[0])),
		uintptr(len(pkt)),
		0,
		uintptr(unsafe.Pointer(&ctrlDest)),
		uintptr(unsafe.Sizeof(ctrlDest)),
	)
	if errSys != 0 {
		return fmt.Errorf("sendto lookup failed: %v", errSys)
	}

	buf := make([]byte, 2048)
	var foundNode, foundPort uint32
	found := false
	deadline := time.Now().Add(1000 * time.Millisecond)

	for time.Now().Before(deadline) {
		ready, err := pollRead(c.fd, 100)
		if err != nil || !ready {
			continue
		}
		var from SockaddrQRTR
		fromLen := uint32(unsafe.Sizeof(from))
		n, _, errSys := syscall.RawSyscall6(
			syscall.SYS_RECVFROM,
			uintptr(c.fd),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			0,
			uintptr(unsafe.Pointer(&from)),
			uintptr(unsafe.Pointer(&fromLen)),
		)
		if errSys != 0 {
			break
		}
		if n >= 20 && binary.LittleEndian.Uint32(buf[0:4]) == QRTR_TYPE_NEW_SERVER {
			srv := binary.LittleEndian.Uint32(buf[4:8])
			if srv == service {
				foundNode = binary.LittleEndian.Uint32(buf[12:16])
				foundPort = binary.LittleEndian.Uint32(buf[16:20])
				found = true
				break
			}
		}
	}

	if !found {
		return fmt.Errorf("service %d not found on QRTR bus", service)
	}

	c.dest = SockaddrQRTR{Family: AF_QIPCRTR, Node: foundNode, Port: foundPort}
	dest := c.dest
	_, _, errSys = syscall.RawSyscall(syscall.SYS_CONNECT, uintptr(c.fd), uintptr(unsafe.Pointer(&dest)), uintptr(unsafe.Sizeof(dest)))
	if errSys != 0 {
		return fmt.Errorf("connect to %d:%d failed: %v", foundNode, foundPort, errSys)
	}

	return nil
}

// Exchange writes a QMI request message and waits for the matching reply (handling indications gracefully).
func (c *QRTRClient) Exchange(msgID uint16, payload []byte) ([]byte, error) {
	c.txid++
	if c.txid == 0 {
		c.txid = 1
	}

	req := make([]byte, 7+len(payload))
	req[0] = 0x00 // Request
	binary.LittleEndian.PutUint16(req[1:3], c.txid)
	binary.LittleEndian.PutUint16(req[3:5], msgID)
	binary.LittleEndian.PutUint16(req[5:7], uint16(len(payload)))
	copy(req[7:], payload)

	// Poll socket write readiness (max 300ms)
	writable, err := pollWrite(c.fd, 300)
	if err != nil || !writable {
		return nil, fmt.Errorf("socket write timeout or busy: %v", err)
	}

	var errSys syscall.Errno
	for attempt := 0; attempt < 5; attempt++ {
		_, _, errSys = syscall.RawSyscall(syscall.SYS_WRITE, uintptr(c.fd), uintptr(unsafe.Pointer(&req[0])), uintptr(len(req)))
		if errSys == 0 {
			break
		}
		if errSys == syscall.EAGAIN || errSys == syscall.EINTR {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		return nil, fmt.Errorf("write error: %v", errSys)
	}
	if errSys != 0 {
		return nil, fmt.Errorf("write error: %v", errSys)
	}

	buf := make([]byte, 2048)
	deadline := time.Now().Add(1000 * time.Millisecond)

	for time.Now().Before(deadline) {
		ready, err := pollRead(c.fd, 100)
		if err != nil || !ready {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		var from SockaddrQRTR
		fromLen := uint32(unsafe.Sizeof(from))
		n, _, errSys := syscall.RawSyscall6(
			syscall.SYS_RECVFROM,
			uintptr(c.fd),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			0,
			uintptr(unsafe.Pointer(&from)),
			uintptr(unsafe.Pointer(&fromLen)),
		)
		if errSys != 0 {
			if errSys == syscall.EINTR || errSys == syscall.EAGAIN {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			return nil, fmt.Errorf("read error: %v", errSys)
		}
		if n >= 7 && buf[0] == 0x02 && binary.LittleEndian.Uint16(buf[1:3]) == c.txid && binary.LittleEndian.Uint16(buf[3:5]) == msgID {
			// Validate Result TLV if present
			if n >= 14 && buf[7] == TLV_RESULT {
				res := binary.LittleEndian.Uint16(buf[10:12])
				errCode := binary.LittleEndian.Uint16(buf[12:14])
				if res != 0 {
					return nil, fmt.Errorf("modem rejected command (res=0x%04x err=0x%04x)", res, errCode)
				}
			}
			return buf[:n], nil
		}
	}
	return nil, fmt.Errorf("timeout waiting for msg 0x%04x reply", msgID)
}

// BindSim binds the active NAS session to SIM slot (0 = SIM 1, 1 = SIM 2).
func (c *QRTRClient) BindSim(slot int) error {
	payload := []byte{0x01, 0x01, 0x00, byte(slot)}
	_, err := c.Exchange(MSG_BIND, payload)
	return err
}
