//@category Analysis
// Scan relevant functions for reads from offset 0x38 and nearby compares/copies involving value 3

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound353ScanSourceReadUses extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round353_source_read_uses.txt";

    private static boolean interesting(String name) {
        String n = name.toLowerCase();
        return n.contains("cortex")
            || n.contains("prompt")
            || n.contains("sdk")
            || n.contains("language_server")
            || n.contains("mixins")
            || n.contains("trajectory")
            || n.contains("implicit")
            || n.contains("generator");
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
                    if ((s.startsWith("ldr w") || s.startsWith("ldur w") || s.startsWith("ldr x") || s.startsWith("ldur x"))
                        && s.contains("#0x38")) {
                        String reg = s.split("[, ]+")[1];
                        Instruction cur = inst;
                        StringBuilder window = new StringBuilder();
                        int score = 0;
                        for (int i = 0; i < 3 && cur != null; i++) cur = cur.getPrevious();
                        for (int i = 0; i < 18 && cur != null; i++) {
                            String line = cur.getAddress() + "\t" + cur.toString();
                            window.append(line).append("\n");
                            String low = cur.toString().toLowerCase();
                            if (low.contains(reg.toLowerCase()) && low.contains("#0x3")) score++;
                            if (low.startsWith("str ") && low.contains(reg.toLowerCase()) && low.contains("#0x38")) score++;
                            cur = cur.getNext();
                        }
                        if (score > 0) {
                            out.println("============================================================");
                            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint());
                            out.println("SEED=" + inst.getAddress() + "\t" + inst.toString());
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
