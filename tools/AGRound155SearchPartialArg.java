//@category Analysis
//Search PartialArg-related function names and decompile small ones

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound155SearchPartialArg extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round155_partialarg.txt";
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        FunctionIterator it = fm.getFunctions(true);
        while (it.hasNext()) {
            Function f = it.next();
            String n = f.getName(true).toLowerCase();
            if (!n.contains("partialarg") && !n.contains("tool_go_proto")) continue;
            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint() + " size=" + f.getBody().getNumAddresses());
            if (f.getBody().getNumAddresses() <= 220) {
                out.println("---");
                DecompileResults res = decomp.decompileFunction(f, 60, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                }
                out.println();
            }
        }
        decomp.dispose();
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
