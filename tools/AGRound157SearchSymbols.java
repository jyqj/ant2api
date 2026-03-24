//@category Analysis
//Search symbols containing moduledata/type names

import ghidra.app.script.GhidraScript;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolIterator;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound157SearchSymbols extends GhidraScript {
  private static final String OUTPUT_FILE = "/tmp/ghidra_round157_symbols.txt";
  @Override
  public void run() throws Exception {
    SymbolTable st = currentProgram.getSymbolTable();
    PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
    SymbolIterator it = st.getAllSymbols(true);
    String[] pats = {"moduledata","firstmoduledata","types","etypes","rodata","itab","rtype","nameoff"};
    while (it.hasNext()) {
      Symbol s = it.next();
      String n = s.getName(true).toLowerCase();
      for (String p : pats) {
        if (n.contains(p)) {
          out.println(s.getAddress() + " :: " + s.getName(true));
          break;
        }
      }
    }
    out.close();
    println("Wrote " + OUTPUT_FILE);
  }
}
