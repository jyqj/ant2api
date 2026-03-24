//@category Analysis
//Search function names related to ChatToolCall / CompletionDelta and decompile small getters

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.ArrayList;
import java.util.List;

public class AGRound150SearchFuncNames extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round150_func_search.txt";
    private static final String[] PATTERNS = {
        "chattoolcall",
        "completiondelta",
        "tool_call",
        "toolcall",
        "provider_assigned",
        "message_id",
        "messageid"
    };

    private static boolean matches(String name) {
        String lower = name.toLowerCase();
        for (String p : PATTERNS) {
            if (lower.contains(p)) return true;
        }
        return false;
    }

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        List<Function> matched = new ArrayList<>();

        FunctionIterator it = fm.getFunctions(true);
        while (it.hasNext() && !monitor.isCancelled()) {
            Function f = it.next();
            String name = f.getName(true);
            if (matches(name)) {
                matched.add(f);
            }
        }

        out.println("match_count=" + matched.size());
        for (Function f : matched) {
            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint() + " size=" + f.getBody().getNumAddresses());
        }

        out.println("\n=== SMALL DECOMPILES ===");
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        for (Function f : matched) {
            long size = f.getBody().getNumAddresses();
            if (size > 260) continue;
            out.println("------------------------------------------------------------");
            out.println("FUNCTION=" + f.getName(true));
            out.println("ADDR=" + f.getEntryPoint());
            out.println("SIZE=" + size);
            DecompileResults res = decomp.decompileFunction(f, 60, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
        }
        decomp.dispose();
        out.close();
        println("Wrote " + OUTPUT_FILE);
    }
}
