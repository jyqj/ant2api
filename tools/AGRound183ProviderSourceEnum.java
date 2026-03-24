//@category Analysis
//Decompile ProviderSource enum helpers

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound183ProviderSourceEnum extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round183_provider_source.txt";
    private static final long[] TARGETS = {0x100719590L, 0x100752b50L};
    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (long addr : TARGETS) {
            Function f = fm.getFunctionAt(toAddr(addr));
            out.println("============================================================");
            out.println("ADDR=0x" + Long.toHexString(addr));
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            if (f != null) {
                DecompileResults res = decomp.decompileFunction(f, 120, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
                }
            }
            out.println();
        }
        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
