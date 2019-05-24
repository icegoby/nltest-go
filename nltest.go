package main

import (
    "fmt"
    "log"
    "net"
    // "reflect"
    "syscall"
    "src-soft.com/hmorioka/ieee80211"
    "src-soft.com/hmorioka/debug"
    // "golang.org/x/sys/unix"
    "unsafe"
    // "github.com/hkwi/nlgo"
    "src-soft.com/hmorioka/nlgo"
    "src-soft.com/hmorioka/nl80211"
)

func main() {
    h := ieee80211.ActionHeader {
        Header: ieee80211.Header {
            FrameControl: ieee80211.IEEE80211_FTYPE_MGMT | ieee80211.IEEE80211_STYPE_ACTION,
            Addr1: [ieee80211.ETH_ALEN]byte{0x01, 0x00, 0x5e, 0x40, 0x01, 0x02},
            Addr2: [ieee80211.ETH_ALEN]byte{0xa8, 0x6d, 0xaa, 0x57, 0x59, 0x68},
            Addr3: [ieee80211.ETH_ALEN]byte{0xa8, 0x6d, 0xaa, 0x57, 0x59, 0x68},
        },
        Category: 50,
    }
    payload := h.Bytes()
    for i := 0; i < 105; i++ {
        payload = append(payload, uint8(i % 0x100))
    }

    iface, err := net.InterfaceByName("wlp1s0")
    if err != nil {
        panic(err)
    }

    state, err := nl80211.Init(iface)
    if err != nil {
        panic(err)
    }
    defer nlgo.NlSocketFree(state.Sock)
    fmt.Printf("%v\n", state.String())

    if err := state.JoinGroup("nl80211", "mlme"); err != nil {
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

    msg := state.Id.Request(nlgo.NL80211_CMD_FRAME, 0, []byte{}, body)

    fmt.Printf("msg %+v\n", msg)
    debug.LHexDump("msg.Data", msg.Data)

    if err := state.Sock.Request(msg.NetlinkMessage); err != nil {
        panic(err)
    }

    data := make([]byte, syscall.Getpagesize())
    for {
        if n, _, _, _, err := syscall.Recvmsg(state.Sock.Fd, data, nil, 0); err != nil {
            panic(err)
        } else if msgs, err := syscall.ParseNetlinkMessage(data[:n]); err != nil {
            log.Print("Y", err)
        } else {
            for _, msg := range msgs {
                genl := (*nlgo.GenlMsghdr)(unsafe.Pointer(&msg.Data[0]))
                // debug.LHexDump("msg", msg.Data)
                if attr, err := nlgo.Nl80211Policy.Parse(msg.Data[nlgo.GENL_HDRLEN:]); err != nil {
                    debug.LPrintf(err.Error())
                } else {
                    debug.LPrintf("NL80211_CMD_%v attrs=%s", nlgo.NL80211_CMD_itoa[genl.Cmd], attr)
                }
            }
        }
    }

}
