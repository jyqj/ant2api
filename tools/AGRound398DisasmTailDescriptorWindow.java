//@category Analysis
// Dump focused instruction windows around tail descriptor/map access logic.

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
import java.util.HashMap;
import java.util.Map;

public class AGRound398DisasmTailDescriptorWindow extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round398_tail_descriptor_window.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long TARGET = 0x101afb860L; // function containing the descriptor usage window
    private static final String[] NEEDLES = {
        "0x10000bd60", // runtime.mapaccess2_faststr
        "0x100022ad0", // runtime.mapIterStart
        "0x100022b40", // runtime.mapIterNext
        "0x10163e9d0", // GetActiveTrajectoriesByWorkspace
        "0x10163ef60"  // GetUserTrajectoryKeyToIdMap
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        Map<Long, String> symbols = loadSymbols();
        Address entry = toAddr(TARGET);
        Function f = fm.getFunctionAt(entry);
        if (f == null) {
            disassemble(entry);
            String desiredName = sanitize(symbols.getOrDefault(TARGET, "FUN_" + Long.toHexString(TARGET)));
            try {
                f = createFunction(entry, desiredName);
                if (f != null) {
                    f.setName(desiredName, SourceType.ANALYSIS);
                }
            } catch (Exception e) {
                f = fm.getFunctionAt(entry);
            }
        }

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            out.println("ENTRY=0x" + Long.toHexString(TARGET));
            if (f == null) {
                return;
            }
            Instruction[] all = collect(listing, f);
            for (int i = 0; i < all.length; i++) {
                String text = all[i].toString().toLowerCase();
                boolean hit = false;
                for (String needle : NEEDLES) {
                    if (text.contains(needle)) {
                        hit = true;
                        break;
                    }
                }
                if (!hit) {
                    continue;
                }
                out.println("============================================================");
                out.println("HIT=" + all[i].getAddress() + "\t" + all[i]);
                int from = Math.max(0, i - 12);
                int to = Math.min(all.length - 1, i + 16);
                for (int j = from; j <= to; j++) {
                    String marker = j == i ? ">>" : "  ";
                    out.println(marker + " " + all[j].getAddress() + "\t" + all[j]);
                }
                out.println();
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }

    private Instruction[] collect(Listing listing, Function f) {
        java.util.ArrayList<Instruction> out = new java.util.ArrayList<>();
        for (Instruction inst = listing.getInstructionAt(f.getEntryPoint());
             inst != null && f.getBody().contains(inst.getAddress());
             inst = inst.getNext()) {
            out.add(inst);
        }
        return out.toArray(new Instruction[0]);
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
