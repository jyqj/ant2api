//@category Analysis
// Decompile aiplatform content.Part getters relevant to range1.

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound358DecompileAiplatformPartGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round358_aiplatform_part_getters.txt";
    private static final long[] TARGETS = {
        0x10149a150L, // Part.GetData
        0x10149a170L, // Part.GetText
        0x10149a1a0L, // Part.GetInlineData
        0x10149a200L, // Part.GetFunctionCall
        0x10149a2c0L, // Part.GetThought
        0x10149a2e0L  // Part.GetThoughtSignature
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                Function f = fm.getFunctionAt(toAddr(t));
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", t));
                out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
                if (f == null) {
                    continue;
                }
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
