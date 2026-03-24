//@category Analysis
// Scan for writes to offset 0xf8 in relevant functions

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound336ScanWritesF8 extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round336_writes_f8.txt";

    private static boolean interesting(String name) {
        String n = name.toLowerCase();
        return n.contains("cortex")
            || n.contains("trajectory")
            || n.contains("prompt")
            || n.contains("hook")
            || n.contains("sdk")
            || n.contains("chatconverter")
            || n.contains("chatconverters")
            || n.contains("generator")
            || n.contains("handler")
            || n.contains("language_server");
    }

    private static boolean isWrite(String s) {
        return s.startsWith("str ")
            || s.startsWith("strb ")
            || s.startsWith("stur ")
            || s.startsWith("stur ")
            || s.startsWith("stp ");
    }

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Listing listing = currentProgram.getListing();
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            FunctionIterator it = fm.getFunctions(true);
            while (it.hasNext()) {
                Function f = it.next();
                if (!interesting(f.getName(true))) continue;
                Instruction inst = listing.getInstructionAt(f.getEntryPoint());
                boolean header = false;
                while (inst != null && f.getBody().contains(inst.getAddress())) {
                    String s = inst.toString().toLowerCase();
                    boolean off = s.contains("#0xf8") || s.contains("#248]");
                    if (off && isWrite(s)) {
                        if (!header) {
                            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint());
                            header = true;
                        }
                        out.println(inst.getAddress() + "\t" + inst.toString());
                    }
                    inst = inst.getNext();
                }
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
