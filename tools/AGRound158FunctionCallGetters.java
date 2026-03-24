//@category Analysis
//Search FunctionCall / Part / PartialArg getters and decompile small ones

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

public class AGRound158FunctionCallGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round158_functioncall_getters.txt";
    private static final String[] MUST_HAVE = {
        "functioncall", "partialarg", "functionresponsepart", "content_go_proto__ptr_part", "tool_go_proto__ptr_functioncall"
    };
    private static final String[] GETTERS = {
        "getid", "getname", "getargs", "getpartialargs", "getstringvalue", "getfunctioncall", "gettext", "getdata", "getinlinedata"
    };

    private static boolean hasAny(String name, String[] pats) {
        String lower = name.toLowerCase();
        for (String p : pats) {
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
            String lower = name.toLowerCase();
            if ((hasAny(lower, MUST_HAVE) && hasAny(lower, GETTERS)) ||
                lower.contains("content_go_proto") && lower.contains("getfunctioncall") ||
                lower.contains("content_go_proto") && lower.contains("gettext") ||
                lower.contains("partialarg") && lower.contains("getstringvalue")) {
                matched.add(f);
            }
        }

        out.println("match_count=" + matched.size());
        for (Function f : matched) {
            out.println("FUNC=" + f.getName(true) + " @ " + f.getEntryPoint() + " size=" + f.getBody().getNumAddresses());
        }

        out.println("\n=== DECOMPILES ===");
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        for (Function f : matched) {
            long size = f.getBody().getNumAddresses();
            if (size > 220) continue;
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
