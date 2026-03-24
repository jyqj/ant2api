//@category Analysis
// Decompile a few non-stack writes to #0xf8 to identify field semantics

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound337DecompileF8Candidates extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round337_f8_candidates.txt";
    private static final long[] TARGETS = {
        0x1013fd1e0L, // buildGeneratorMetadata
        0x10141afb0L, // apiServerModelResponseStream.Msg
        0x10150c7f0L, // UserImplicitTrajectoryWrapper.AddOrUpdateCascadeStep
        0x101885220L, // CodeActionHandler.Handle.func2
        0x1018973a0L  // CompletionProvider.HandleCommandOrTab
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long target : TARGETS) {
                Function f = fm.getFunctionAt(toAddr(target));
                out.println("============================================================");
                out.println(String.format("TARGET=0x%x", target));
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
