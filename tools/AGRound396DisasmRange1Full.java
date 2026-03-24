//@category Analysis
// Dump full disassembly of getStreamingTextCompletion-range1.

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

public class AGRound396DisasmRange1Full extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round396_disasm_range1_full.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long TARGET = 0x1014c8ba0L;

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        Map<Long, String> symbols = loadSymbols();
        Address addr = toAddr(TARGET);
        Function f = fm.getFunctionAt(addr);
        if (f == null) {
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
            if (f != null) {
                for (Instruction inst = listing.getInstructionAt(f.getEntryPoint());
                     inst != null && f.getBody().contains(inst.getAddress());
                     inst = inst.getNext()) {
                    out.println(inst.getAddress() + "\t" + inst);
                }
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
