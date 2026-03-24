//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.symbol.*;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound241RefsShrinkPromptComponents extends GhidraScript {
  public void run() throws Exception {
    long a=0x1013edd70L;
    FunctionManager fm=currentProgram.getFunctionManager();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round241_refs_shrink_prompt_components.txt"))){
      Reference[] refs=getReferencesTo(toAddr(a));
      out.println("REFCOUNT="+refs.length);
      for(Reference r: refs){
        Function f=fm.getFunctionContaining(r.getFromAddress());
        out.println(r.getFromAddress()+" :: "+(f==null?"<none>":f.getName(true))+" :: "+r.getReferenceType());
      }
    }
    println("Wrote /tmp/ghidra_round241_refs_shrink_prompt_components.txt");
  }
}
