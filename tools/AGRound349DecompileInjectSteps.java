//@category Analysis
// Decompile injectSteps and inspect injectedStep-related call wrappers

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound349DecompileInjectSteps extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round349_injectsteps.txt";
    private static final long[] TARGETS = {
        0x10143b270L,
        0x10143dd90L,
        0x10143e080L
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", t));
                Function f = fm.getFunctionAt(toAddr(t));
                if (f == null) {
                    out.println("[NO FUNCTION]");
                    continue;
                }
                out.println("FUNCTION=" + f.getName(true));
                out.println("SIZE=" + f.getBody().getNumAddresses());
                DecompileResults res = decomp.decompileFunction(f, 120, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
                out.println();
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
