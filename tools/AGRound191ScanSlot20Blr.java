//@category Analysis
//Scan for ARM64 pattern: ldr xN, [xM,#0x20] followed by blr xN within a few instructions

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.InstructionIterator;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.scalar.Scalar;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound191ScanSlot20Blr extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round191_slot20_blr.txt";

    @Override
    public void run() throws Exception {
        Listing listing = currentProgram.getListing();
        FunctionManager fm = currentProgram.getFunctionManager();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        InstructionIterator it = listing.getInstructions(true);
        while (it.hasNext() && !monitor.isCancelled()) {
            Instruction ins = it.next();
            if (!"ldr".equalsIgnoreCase(ins.getMnemonicString())) continue;
            Object[] objs = ins.getOpObjects(1);
            if (objs == null || objs.length < 2) continue;
            Scalar off = null;
            for (Object o : objs) {
                if (o instanceof Scalar) {
                    off = (Scalar)o;
                    break;
                }
            }
            if (off == null || off.getSignedValue() != 0x20) continue;
            String dest = ins.getDefaultOperandRepresentation(0);
            if (!dest.startsWith("x")) continue;
            String reg = dest.trim();
            Instruction cur = ins.getNext();
            int steps = 0;
            while (cur != null && steps < 4) {
                if ("blr".equalsIgnoreCase(cur.getMnemonicString())) {
                    String op = cur.getDefaultOperandRepresentation(0).trim();
                    if (reg.equals(op)) {
                        Function f = fm.getFunctionContaining(ins.getAddress());
                        out.println(ins.getAddress() + " -> " + cur.getAddress() + "\t" + (f == null ? "<none>" : f.getName(true)) + "\t" + ins + "\t" + cur);
                        break;
                    }
                }
                cur = cur.getNext();
                steps++;
            }
        }
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
