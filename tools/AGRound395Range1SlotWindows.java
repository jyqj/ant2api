//@category Analysis
// Dump focused instruction windows around slot accesses and calls in getStreamingTextCompletion-range1.

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.SourceType;

import java.io.BufferedReader;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

public class AGRound395Range1SlotWindows extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round395_range1_slot_windows.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long TARGET = 0x1014c8ba0L; // getStreamingTextCompletion-range1

    private static final String[] NEEDLES = {
        "0x268", "0x26c", "0x270", "0x278", "0x290", "0x298", "0x2a8",
        "0x198", "0x1a0", "0x1a8", "0x1b0", "0x1b4", "0x1b8",
        "0x2f8", "0x300", "0x308", "0x310", "0x318"
    };

    private static final String[] CALLS = {
        "0x1014cfb30", // constructCodeAssistEndpointWithParams
        "0x1014cfcf0", // setHeaders
        "0x1014da6b0", // sendStreamRequest
        "0x1014d0ba0", // RecordConversationOffered
        "0x1014c8200", // getSessionID
        "0x1014cb280", // BuildGenerateContentRequest
        "0x1014caf70", // buildToolConfig
        "0x1014cad40", // buildFunctionDeclarations
        "0x1014da6b0", // sendStreamRequest
        "0x1014d6ab0"  // getCAICProject
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        Map<Long, String> symbols = loadSymbols();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        if (f == null) {
            Address addr = toAddr(TARGET);
            disassemble(addr);
            String desiredName = sanitize(symbols.getOrDefault(TARGET, "FUN_" + Long.toHexString(TARGET)));
            try {
                f = createFunction(addr, desiredName);
                if (f != null) {
                    f.setName(desiredName, SourceType.ANALYSIS);
                }
            } catch (Exception e) {
                f = fm.getFunctionAt(addr);
            }
        }
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            out.println("ENTRY=0x" + Long.toHexString(TARGET));
            if (f == null) {
                return;
            }

            List<Instruction> all = new ArrayList<>();
            for (Instruction inst = listing.getInstructionAt(f.getEntryPoint());
                 inst != null && f.getBody().contains(inst.getAddress());
                 inst = inst.getNext()) {
                all.add(inst);
            }

            Set<Integer> hits = new LinkedHashSet<>();
            for (int i = 0; i < all.size(); i++) {
                String text = all.get(i).toString().toLowerCase();
                for (String needle : NEEDLES) {
                    if (text.contains(needle)) {
                        hits.add(i);
                    }
                }
                for (String call : CALLS) {
                    if (text.contains(call)) {
                        hits.add(i);
                    }
                }
            }

            for (int idx : hits) {
                out.println("============================================================");
                out.println("HIT_INDEX=" + idx);
                int from = Math.max(0, idx - 8);
                int to = Math.min(all.size() - 1, idx + 12);
                for (int i = from; i <= to; i++) {
                    Instruction inst = all.get(i);
                    String marker = i == idx ? ">>" : "  ";
                    out.println(marker + " " + inst.getAddress() + "\t" + inst);
                }
                out.println();
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }

    private Map<Long, String> loadSymbols() throws Exception {
        Map<Long, String> out = new HashMap<>();
        try (BufferedReader reader = new BufferedReader(new FileReader(SYMBOLS_FILE))) {
            String line;
            while ((line = reader.readLine()) != null) {
                String[] parts = line.split("\t", 2);
                if (parts.length != 2) {
                    continue;
                }
                long addr = Long.parseUnsignedLong(parts[0].replace("0x", ""), 16);
                out.put(addr, parts[1]);
            }
        }
        return out;
    }

    private String sanitize(String value) {
        return value.replace("/", "_")
            .replace("*", "ptr_")
            .replace("(", "_")
            .replace(")", "_")
            .replace("[", "_")
            .replace("]", "_")
            .replace("{", "_")
            .replace("}", "_")
            .replace(" ", "_")
            .replace(",", "_")
            .replace(";", "_")
            .replace("<", "_")
            .replace(">", "_");
    }
}
