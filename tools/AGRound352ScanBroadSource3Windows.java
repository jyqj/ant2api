//@category Analysis
// Broad scan for writes to offset 0x38 with nearby constant 3 in relevant packages

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound352ScanBroadSource3Windows extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round352_broad_source3.txt";

    private static boolean interesting(String name) {
        String n = name.toLowerCase();
        return n.contains("cortex")
            || n.contains("prompt_")
            || n.contains("prompt.")
            || n.contains("sdk")
            || n.contains("language_server")
            || n.contains("generator")
            || n.contains("mixins")
            || n.contains("implicit");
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
                while (inst != null && f.getBody().contains(inst.getAddress())) {
                    String s = inst.toString().toLowerCase();
                    if ((s.startsWith("str w") || s.startsWith("str ")) && s.contains("#0x38")) {
                        Instruction cur = inst;
                        StringBuilder window = new StringBuilder();
                        int match3 = 0;
                        for (int i = 0; i < 8 && cur != null; i++) cur = cur.getPrevious();
                        for (int i = 0; i < 18 && cur != null; i++) {
                            String line = cur.getAddress() + "\t" + cur.toString();
                            window.append(line).append("\n");
                            String low = cur.toString().toLowerCase();
                            if (low.contains("#0x3")) match3++;
                            cur = cur.getNext();
                        }
                        if (match3 > 0) {
                            out.println("============================================================");
                            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint());
                            out.println("TARGET_INST=" + inst.getAddress() + "\t" + inst.toString());
                            out.print(window.toString());
                        }
                    }
                    inst = inst.getNext();
                }
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
