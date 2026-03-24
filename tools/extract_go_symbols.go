package main

import (
	"debug/gosym"
	"debug/macho"
	"encoding/binary"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	binPath := "/Applications/Antigravity.app/Contents/Resources/app/extensions/antigravity/bin/language_server_macos_arm"
	outPath := "/tmp/go_symbols.txt"

	f, err := macho.Open(binPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "macho.Open: %v\n", err)
		os.Exit(1)
	}
	defer f.Close()

	// Try debug/gosym first
	symtabSec := f.Section("__gosymtab")
	pclnSec := f.Section("__gopclntab")
	textSec := f.Section("__text")

	// Also try alternative section names
	if pclnSec == nil {
		for _, sec := range f.Sections {
			if strings.Contains(sec.Name, "gopcln") {
				fmt.Fprintf(os.Stderr, "Using section %s as pclntab\n", sec.Name)
				pclnSec = sec
			}
		}
	}

	if textSec == nil {
		fmt.Fprintf(os.Stderr, "No __text section\n")
		os.Exit(1)
	}

	textAddr := textSec.Addr
	fmt.Fprintf(os.Stderr, "__text addr=0x%x\n", textAddr)

	if pclnSec != nil {
		pclnData, err := pclnSec.Data()
		if err != nil {
			fmt.Fprintf(os.Stderr, "pclntab data: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "pclntab: %s addr=0x%x size=%d\n", pclnSec.Name, pclnSec.Addr, len(pclnData))

		var symData []byte
		if symtabSec != nil {
			symData, _ = symtabSec.Data()
		}

		// Try debug/gosym
		lt := gosym.NewLineTable(pclnData, textAddr)
		if lt == nil {
			fmt.Fprintf(os.Stderr, "gosym.NewLineTable returned nil\n")
			fmt.Fprintf(os.Stderr, "Falling back to manual parsing\n")
			manualParse(pclnData, textAddr, outPath)
			return
		}

		tab, err := gosym.NewTable(symData, lt)
		if err != nil {
			fmt.Fprintf(os.Stderr, "gosym.NewTable: %v\n", err)
			fmt.Fprintf(os.Stderr, "Using LineTable directly\n")
			useLineTable(lt, pclnData, textAddr, outPath)
			return
		}

		// Success with full table
		fmt.Fprintf(os.Stderr, "gosym.NewTable OK, funcs=%d\n", len(tab.Funcs))

		out, _ := os.Create(outPath)
		defer out.Close()

		for _, fn := range tab.Funcs {
			fmt.Fprintf(out, "0x%x\t%s\n", fn.Entry, fn.Name)
		}

		fmt.Fprintf(os.Stderr, "Written %d symbols to %s\n", len(tab.Funcs), outPath)
		printInteresting(tab.Funcs)
	} else {
		fmt.Fprintf(os.Stderr, "No pclntab section found\n")
		os.Exit(1)
	}
}

func useLineTable(lt *gosym.LineTable, pclnData []byte, textAddr uint64, outPath string) {
	// The LineTable has the parsed pclntab, try to use its internal data
	// to extract function names and addresses

	// Parse manually from the raw pclntab data
	manualParse(pclnData, textAddr, outPath)
}

func manualParse(pclnData []byte, textAddr uint64, outPath string) {
	magic := binary.LittleEndian.Uint32(pclnData[0:4])
	ptrSize := int(pclnData[7])
	fmt.Fprintf(os.Stderr, "Manual parse: magic=0x%x ptrSize=%d\n", magic, ptrSize)

	readN := func(off int) uint64 {
		if ptrSize == 8 {
			return binary.LittleEndian.Uint64(pclnData[off : off+8])
		}
		return uint64(binary.LittleEndian.Uint32(pclnData[off : off+4]))
	}

	ps := ptrSize
	nfunc := readN(8)
	funcnameOff := int(readN(8 + 3*ps))
	pclnOff := int(readN(8 + 7*ps))

	fmt.Fprintf(os.Stderr, "nfunc=%d funcnameOff=0x%x pclnOff=0x%x\n", nfunc, funcnameOff, pclnOff)

	// In Go 1.18+ the functab is stored right after the _func records table
	// But we need to find it. Alternative: look at the pclntab data starting
	// from just after all named tables.
	//
	// Another approach: The first _func record in pclntab[pclnOff:] should have
	// an entryOff that when added to textAddr gives a valid function address.
	// The _func struct layout (Go 1.18+):
	//   entryOff  uint32  (offset from textAddr)
	//   nameOff   int32   (offset into funcnametab)
	//   args      int32
	//   deferreturn uint32
	//   pcsp      uint32
	//   pcfile    uint32
	//   pcln      uint32
	//   npcdata   uint32
	//   cuOffset  uint32
	//   startLine int32
	//   funcID    uint8
	//   flag      uint8
	//   ...

	// Try to find functab by scanning backward from end or forward from pclnOff
	// The functab entries are pairs of (uint32 entryoff, uint32 funcoff)
	// where funcoff points into pclntab at a _func record

	// Strategy: iterate _func records directly from pclnOff
	// Each _func has a fixed minimum size. We can walk through them if we know
	// the size. But without knowing npcdata/nfuncdata per func, we can't walk sequentially.

	// Better strategy: the functab is typically laid out as:
	// functab[0].entryoff, functab[0].funcoff, functab[1].entryoff, ...
	// where funcoff values point to offsets >= pclnOff
	// and entryoff values are monotonically increasing

	// Scan the pclntab data for a region of uint32 pairs where:
	// - even-indexed uint32s (entryoffs) are monotonically increasing
	// - odd-indexed uint32s (funcoffs) are all >= pclnOff and < len(pclnData)

	// The functab should be after all the other tables
	// Start scanning from after the pclnOff table
	// The pclnOff table size is roughly nfunc * (some _func size)

	// First, let's try to read the first _func at pclnOff and validate
	if pclnOff+8 < len(pclnData) {
		entryOff0 := binary.LittleEndian.Uint32(pclnData[pclnOff : pclnOff+4])
		nameOff0 := binary.LittleEndian.Uint32(pclnData[pclnOff+4 : pclnOff+8])
		pc0 := textAddr + uint64(entryOff0)

		name0 := readName(pclnData, funcnameOff, int(nameOff0))
		fmt.Fprintf(os.Stderr, "First _func: entryOff=0x%x nameOff=%d PC=0x%x name=%q\n",
			entryOff0, nameOff0, pc0, name0)
	}

	// Search for functab: scan data for a sequence of nfunc pairs
	// where pair[i].funcoff >= pclnOff
	fmt.Fprintf(os.Stderr, "Searching for functab...\n")

	type candidate struct {
		offset int
		count  int
	}
	var best candidate

	// We'll scan in chunks, looking for runs of valid-looking functab entries
	totalSize := len(pclnData)
	for scanOff := pclnOff; scanOff < totalSize-16; scanOff += 4 {
		// Try this offset as functab start
		entryOff := binary.LittleEndian.Uint32(pclnData[scanOff : scanOff+4])
		funcOff := binary.LittleEndian.Uint32(pclnData[scanOff+4 : scanOff+8])

		// Validate: funcOff should point to a _func in pclnOff region
		if funcOff < uint32(pclnOff) || funcOff >= uint32(totalSize) {
			continue
		}

		// Check if the _func at funcOff has the same entryOff
		if int(funcOff)+4 >= totalSize {
			continue
		}
		funcEntryOff := binary.LittleEndian.Uint32(pclnData[funcOff : funcOff+4])
		if funcEntryOff != entryOff {
			continue
		}

		// Found a valid start candidate, count consecutive valid entries
		count := 0
		prevEntry := uint32(0)
		for i := 0; i < int(nfunc)+1; i++ {
			off := scanOff + i*8
			if off+8 > totalSize {
				break
			}
			eOff := binary.LittleEndian.Uint32(pclnData[off : off+4])
			fOff := binary.LittleEndian.Uint32(pclnData[off+4 : off+8])

			if i > 0 && eOff < prevEntry {
				break
			}
			if fOff < uint32(pclnOff) && i < int(nfunc) {
				break
			}

			prevEntry = eOff
			count++
		}

		if count > best.count {
			best = candidate{scanOff, count}
			if count >= int(nfunc) {
				break
			}
		}

		// Skip ahead if we found a decent run
		if count > 100 {
			break
		}
	}

	fmt.Fprintf(os.Stderr, "Best functab candidate: offset=0x%x count=%d (need %d)\n",
		best.offset, best.count, nfunc)

	if best.count < 10 {
		fmt.Fprintf(os.Stderr, "Could not find functab, aborting\n")
		os.Exit(1)
	}

	// Extract symbols using the found functab
	type sym struct {
		pc   uint64
		name string
	}
	var symbols []sym

	for i := 0; i < best.count && i < int(nfunc); i++ {
		off := best.offset + i*8
		if off+8 > totalSize {
			break
		}
		entryOff := binary.LittleEndian.Uint32(pclnData[off : off+4])
		funcOff := binary.LittleEndian.Uint32(pclnData[off+4 : off+8])

		if int(funcOff)+8 > totalSize {
			continue
		}

		nameOff := binary.LittleEndian.Uint32(pclnData[funcOff+4 : funcOff+8])
		name := readName(pclnData, funcnameOff, int(nameOff))

		if len(name) > 0 && len(name) < 500 {
			pc := textAddr + uint64(entryOff)
			symbols = append(symbols, sym{pc, name})
		}
	}

	sort.Slice(symbols, func(i, j int) bool { return symbols[i].pc < symbols[j].pc })
	fmt.Fprintf(os.Stderr, "Extracted %d symbols\n", len(symbols))

	out, _ := os.Create(outPath)
	defer out.Close()
	for _, s := range symbols {
		fmt.Fprintf(out, "0x%x\t%s\n", s.pc, s.name)
	}
	fmt.Fprintf(os.Stderr, "Written to %s\n", outPath)

	// Print interesting
	interesting := []string{
		"metadata_provider", "codeassistclient", "ClientMetadata",
		"device_fingerprint", "DeviceFingerprint", "fingerprint",
		"setHeaders", "SetHeaders", "Initialize", "updateMetadata",
		"GetMetadata", "SafeGetMetadata", "buildClientMetadata",
		"BuildGenerateContentRequest", "postCodeAssistBackend",
		"sendStreamRequest", "getOAuth2Config", "OAuth",
		"RecordClientEvent", "RecordCodeAssistMetrics",
	}
	fmt.Fprintf(os.Stderr, "\n--- Interesting symbols ---\n")
	for _, s := range symbols {
		for _, pat := range interesting {
			if strings.Contains(s.name, pat) {
				fmt.Fprintf(os.Stderr, "  0x%x  %s\n", s.pc, s.name)
				break
			}
		}
	}
}

func readName(data []byte, funcnameOff, nameOff int) string {
	start := funcnameOff + nameOff
	if start < 0 || start >= len(data) {
		return ""
	}
	end := start
	for end < len(data) && data[end] != 0 && end-start < 512 {
		end++
	}
	return string(data[start:end])
}

func printInteresting(funcs []gosym.Func) {
	interesting := []string{
		"metadata_provider", "codeassistclient", "ClientMetadata",
		"device_fingerprint", "DeviceFingerprint", "fingerprint",
		"setHeaders", "SetHeaders", "Initialize", "updateMetadata",
		"GetMetadata", "SafeGetMetadata", "buildClientMetadata",
		"BuildGenerateContentRequest", "postCodeAssistBackend",
		"sendStreamRequest", "getOAuth2Config", "OAuth",
		"RecordClientEvent", "RecordCodeAssistMetrics",
	}
	fmt.Fprintf(os.Stderr, "\n--- Interesting symbols ---\n")
	for _, fn := range funcs {
		for _, pat := range interesting {
			if strings.Contains(fn.Name, pat) {
				fmt.Fprintf(os.Stderr, "  0x%x  %s\n", fn.Entry, fn.Name)
				break
			}
		}
	}
}
