//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound245ContextSnippetTypeStrings extends GhidraScript {
  static final long[] ADDRS={0x10071c920L,0x100756930L};
  public void run() throws Exception {
    DecompInterface d=new DecompInterface(); d.openProgram(currentProgram);
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round245_context_snippet_type.txt"))){
      for(long a:ADDRS){
        Function f=fm.getFunctionAt(toAddr(a));
        out.println("=== 0x"+Long.toHexString(a)+" "+(f==null?"<none>":f.getName(true))+" ===");
        if(f!=null){
          DecompileResults r=d.decompileFunction(f,60,monitor);
          if(r.decompileCompleted() && r.getDecompiledFunction()!=null) out.println(r.getDecompiledFunction().getC());
        }
        out.println();
      }
    }
    d.dispose();
    println("Wrote /tmp/ghidra_round245_context_snippet_type.txt");
  }
}
