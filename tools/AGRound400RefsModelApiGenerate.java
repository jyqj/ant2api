//@category Analysis
// List callers/xrefs for current modelapiccpa chat generation functions.

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.SourceType;

import java.io.BufferedReader;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.HashMap;
import java.util.Map;

public class AGRound400RefsModelApiGenerate extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round400_refs_modelapi_generate.txt";
    private static final String SYMBOLS_FILE = "/tmp/go_symbols.txt";
    private static final long[] TARGETS = {
        0x101a43190L, // modelapiccpa.Client.Generate
        0x101a432d0L, // modelapiccpa.Client.modelRequestToGetChatMessageRequest
        0x101a439a0L  // modelapiccpa.Client.GetChatMessage
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        ReferenceManager refman = currentProgram.getReferenceManager();
        Listing listing = currentProgram.getListing();
        Map<Long, String> symbols = loadSymbols();

        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long target : TARGETS) {
                Address addr = toAddr(target);
                Function f = fm.getFunctionAt(addr);
                if (f == null) {
                    disassemble(addr);
                    try {
                        f = createFunction(addr, sanitize(symbols.getOrDefault(target, "FUN_" + Long.toHexString(target))));
                        if (f != null) {
                            f.setName(sanitize(symbols.getOrDefault(target, "FUN_" + Long.toHexString(target))), SourceType.ANALYSIS);
                        }
                    } catch (Exception e) {
                        f = fm.getFunctionAt(addr);
                    }
                }
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", target));
                out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
                ReferenceIterator refs = refman.getReferencesTo(addr);
                while (refs.hasNext()) {
                    Reference ref = refs.next();
                    Address from = ref.getFromAddress();
                    Function caller = fm.getFunctionContaining(from);
                    Instruction ins = listing.getInstructionAt(from);
                    out.println(from + " :: " + ref.getReferenceType() + " :: " +
                        (caller == null ? "<no-func>" : caller.getName(true)) + " :: " +
                        (ins == null ? "<no-ins>" : ins.toString()));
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
