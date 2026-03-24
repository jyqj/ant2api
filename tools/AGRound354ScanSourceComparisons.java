//@category Analysis
// Scan for source(+0x38) reads followed by comparisons to small constants

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public class AGRound354ScanSourceComparisons extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round354_source_cmps.txt";
    private static final Pattern READ = Pattern.compile("^(ldr|ldur)\\s+w(\\d+),\\s*\\[x\\d+, #0x38\\].*$", Pattern.CASE_INSENSITIVE);

    private static boolean interesting(String name) {
        String n = name.toLowerCase();
        return n.contains("cortex")
            || n.contains("prompt")
            || n.contains("sdk")
            || n.contains("language_server")
            || n.contains("mixins")
            || n.contains("implicit")
            || n.contains("trajectory")
            || n.contains("generator")
            || n.contains("chatconverter");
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
                    String s = inst.toString();
                    Matcher m = READ.matcher(s);
                    if (m.matches()) {
                        String reg = "w" + m.group(2);
                        Instruction cur = inst;
                        StringBuilder window = new StringBuilder();
                        boolean matched = false;
                        for (int i = 0; i < 3 && cur != null; i++) cur = cur.getPrevious();
                        for (int i = 0; i < 18 && cur != null; i++) {
                            String line = cur.getAddress() + "\t" + cur.toString();
                            window.append(line).append("\n");
                            String low = cur.toString().toLowerCase();
                            if ((low.startsWith("cmp ") || low.startsWith("subs ")) && low.contains(reg) &&
                                (low.contains("#0x3") || low.contains("#0x4") || low.contains("#0x5") || low.contains("#0x6"))) {
                                matched = true;
                            }
                            cur = cur.getNext();
                        }
                        if (matched) {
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
