//@category Analysis
// Decompile PreToolHookConverter.applyPreToolHooks

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound347DecompileApplyPreToolHooks extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round347_apply_pre_tool_hooks.txt";
    private static final long TARGET = 0x10143b9c0L;

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Function f = fm.getFunctionAt(toAddr(TARGET));
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println(String.format("TARGET=0x%x", TARGET));
            out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
            if (f != null) {
                out.println("SIZE=" + f.getBody().getNumAddresses());
                DecompileResults res = decomp.decompileFunction(f, 120, monitor);
                if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                    out.println(res.getDecompiledFunction().getC());
                } else {
                    out.println("[DECOMPILATION FAILED]");
                }
            }
        }
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }
}
