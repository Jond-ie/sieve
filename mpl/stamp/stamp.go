// Copyright (c) 2020 RethinkDNS and its authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at http://mozilla.org/MPL/2.0/.
//
// From celzero/firestack intra/dnsx/rethinkdns.go (flagtostamp, encode, uint16tobyte,
// countSetBits), trimmed to the version 1 base64 stamp used here.

package main

import (
	b64 "encoding/base64"
	"encoding/binary"
	"slices"

	"github.com/celzero/gotrie/trie"
)

// stampFor turns blocklist values (the "value" field of blocklists.json) into a Rethink
// stamp ("1:..."), the same string rethinkdns.com/configure puts in a resolver URL.
func stampFor(values []int) string {
	if len(values) == 0 {
		return ""
	}
	fl := make([]uint16, 0, len(values))
	for _, v := range values {
		fl = append(fl, uint16(v))
	}
	return "1:" + b64.URLEncoding.EncodeToString(uint16tobyte(flagtostamp(fl)))
}

func flagtostamp(fl []uint16) []uint16 {
	const u1 = uint16(1)
	res := []uint16{0}
	w := trie.W
	uw := uint16(w)
	for _, val := range fl {
		hindex := val / uw
		pos := val % uw
		h := &res[0]
		n := uint16(0)
		if len(res) == 1 {
			*h |= u1 << (15 - hindex)
			n |= u1 << (15 - pos)
			res = append(res, n)
			continue
		}
		mm := int(uw - hindex)
		ww := trie.MaskLo[w]
		if mm < 0 || len(ww) <= 0 || mm >= len(ww) {
			continue
		}
		hmask := *h & ww[mm]
		databit := *h >> (15 - hindex)
		dataindex := countSetBits(hmask) + 1
		if (databit & 0x1) == 1 {
			n = res[dataindex]
			n |= u1 << (15 - pos)
			res[dataindex] = n
		} else {
			*h |= u1 << (15 - hindex)
			n |= u1 << (15 - pos)
			nxt := slices.Clone(res[:dataindex])
			nxt = append(nxt, n)
			if dataindex < len(res) {
				nxt = append(nxt, res[dataindex:]...)
			}
			res = nxt
		}
	}
	return res
}

func uint16tobyte(u16 []uint16) []byte {
	bytes := make([]byte, len(u16)*2)
	for i, v := range u16 {
		binary.LittleEndian.PutUint16(bytes[i*2:(i+1)*2], v)
	}
	return bytes
}

func countSetBits(n uint16) int {
	return trie.BitsetTable256[n&0xff] + trie.BitsetTable256[(n>>8)&0xff]
}
