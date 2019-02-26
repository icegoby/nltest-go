package main

import (
    "fmt"
    "net"
    // "reflect"
    "syscall"
    "src-soft.com/hmorioka/ieee80211"
    "golang.org/x/sys/unix"
    "github.com/hkwi/nlgo"
)

type nl80211_state struct {
    sock    *nlgo.NlSock
    id      *nlgo.GenlFamily
}

func (s *nl80211_state) String() string {
    return fmt.Sprintf("sock: %+v, id: %v", *s.sock, s.id)
}

func nl80211_init() *nl80211_state {
    state := new(nl80211_state)
    state.sock = nlgo.NlSocketAlloc()
    if err := nlgo.GenlConnect(state.sock); err != nil {
        panic(err)
    }
    if err := nlgo.NlSocketSetBufferSize(state.sock, 8192, 8192); err != nil {
        panic(err)
    }
    if err := unix.SetsockoptInt(state.sock.Fd, unix.SOL_NETLINK, unix.NETLINK_EXT_ACK, 1); err != nil {
        panic(err)
    }
    id, err := nlgo.GenlCtrlResolve(state.sock, "nl80211")
    if err != nil {
        panic(err)
    }
    state.id = new(nlgo.GenlFamily)
    state.id.Id = id
    state.id.Name = "nl80211"

    return state
}

func main() {
    h := ieee80211.ActionHeader {
        Header: ieee80211.Header {
            FrameControl: ieee80211.IEEE80211_FTYPE_MGMT | ieee80211.IEEE80211_STYPE_ACTION,
            Addr1: [ieee80211.ETH_ALEN]byte{0x01, 0x00, 0x5e, 0x40, 0x01, 0x02},
            Addr2: [ieee80211.ETH_ALEN]byte{0xb0, 0xc0, 0x90, 0x92, 0x40, 0x8f},
            Addr3: [ieee80211.ETH_ALEN]byte{0xb0, 0xc0, 0x90, 0x92, 0x40, 0x8f},
        },
        Category: 40,
    }
    payload := h.Bytes()
    for i := 0; i < 100; i++ {
        payload = append(payload, uint8(i % 0x100))
    }

    state := nl80211_init()
    defer nlgo.NlSocketFree(state.sock)
    fmt.Printf("%v\n", state.String())

    iface, err := net.InterfaceByName("wlp1s0")
    if err != nil {
        panic(err)
    }

    ifindex := nlgo.U32(iface.Index)
    attr := syscall.NlAttr {
        Type: nlgo.NL80211_ATTR_IFINDEX,
    }
    body := ifindex.Build(attr)

    attr = syscall.NlAttr {
        Type: nlgo.NL80211_ATTR_FRAME,
    }
    b := nlgo.Binary(payload)
    bb := b.Build(attr)
    body = append(body, bb...)

    msg := state.id.Request(nlgo.NL80211_CMD_FRAME, 0, []byte{}, body)

    fmt.Printf("msg %+v\n", msg)

    if err := state.sock.Request(msg.NetlinkMessage); err != nil {
        panic(err)
    }
}
