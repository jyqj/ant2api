//@category Analysis
//Decompile outer GetStreamingExternalChatCompletions and sibling closures

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

public class AGRound165ByomOuterCapture extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round165_byom_outer.txt";
    private static final long[] EXTRA_TARGETS = {
        0x1014ea820L, // CodeAssistClient.GetStreamingExternalChatCompletions
        0x1014eaf30L, // CodeAssistClient.GetStreamingExternalChatCompletions.func1.4
        0x1014eb5a0L  // StreamGenerateContent
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        List<Function> targets = new ArrayList<>();

        for (long addr : EXTRA_TARGETS) {
            Function f = fm.getFunctionAt(toAddr(addr));
            if (f != null && !targets.contains(f)) {
                targets.add(f);
            }
        }

        FunctionIterator it = fm.getFunctions(true);
        while (it.hasNext() && !monitor.isCancelled()) {
            Function f = it.next();
            String full = f.getName(true);
            if (full.contains("GetStreamingExternalChatCompletions")) {
                if (!targets.contains(f)) targets.add(f);
            }
        }

        targets.sort(Comparator.comparing(f -> f.getEntryPoint().getOffset()));

        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        out.println("match_count=" + targets.size());
        for (Function f : targets) {
            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint() + " size=" + f.getBody().getNumAddresses());
        }
        out.println();
        out.println("=== DECOMPILES ===");

        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        for (Function f : targets) {
            long size = f.getBody().getNumAddresses();
            if (size > 5000) continue;
            out.println("------------------------------------------------------------");
            out.println("FUNCTION=" + f.getName(true));
            out.println("ADDR=" + f.getEntryPoint());
            out.println("SIZE=" + size);
            DecompileResults res = decomp.decompileFunction(f, 180, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED] " + res.getErrorMessage());
            }
            out.println();
        }
        decomp.dispose();
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
