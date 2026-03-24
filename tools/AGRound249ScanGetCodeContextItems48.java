//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound249ScanGetCodeContextItems48 extends GhidraScript {
  public void run() throws Exception {
    long addr=0x100af9dc0L;
    Function f=currentProgram.getFunctionManager().getFunctionAt(toAddr(addr));
    Listing l=currentProgram.getListing();
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round249_getcodecontext_48.txt"))){
      out.println("FUNCTION="+(f==null?"<none>":f.getName(true)));
      Instruction inst=l.getInstructionAt(f.getEntryPoint());
      while(inst!=null && f.getBody().contains(inst.getAddress())){
        String s=inst.toString();
        if(s.contains("#0x48") || s.contains("#48]")) out.println(inst.getAddress()+"\t"+s);
        inst=inst.getNext();
      }
    }
    println("Wrote /tmp/ghidra_round249_getcodecontext_48.txt");
  }
}
