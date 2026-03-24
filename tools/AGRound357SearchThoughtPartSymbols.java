//@category Analysis
// Search thought/part/signature related symbols and functions.

import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.Locale;

public class AGRound357SearchThoughtPartSymbols extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round357_thought_part_symbols.txt";

    private boolean hit(String name) {
        if (name == null) return false;
        String lower = name.toLowerCase(Locale.ROOT);
        return lower.contains("thought") ||
               lower.contains("signature") ||
               lower.contains("part_") ||
               lower.contains("_part_") ||
               lower.contains("functioncall") ||
               lower.contains("content_go_proto");
    }

    @Override
    public void run() throws Exception {
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.println("=== FUNCTIONS ===");
            FunctionIterator fit = currentProgram.getFunctionManager().getFunctions(true);
            while (fit.hasNext() && !monitor.isCancelled()) {
                Function f = fit.next();
                String name = f.getName(true);
                if (hit(name)) {
                    out.printf("FUNC=%s @ %s size=%d%n", name, f.getEntryPoint(), f.getBody().getNumAddresses());
                }
            }

            out.println("=== SYMBOLS ===");
            SymbolTable st = currentProgram.getSymbolTable();
            SymbolIterator sit = st.getAllSymbols(true);
            while (sit.hasNext() && !monitor.isCancelled()) {
                Symbol s = sit.next();
                String name = s.getName();
                if (hit(name)) {
                    out.printf("SYM=%s @ %s type=%s%n", name, s.getAddress(), s.getSymbolType());
                }
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
