//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound224ScanHandle388 extends GhidraScript {
  public void run() throws Exception {
    Listing listing=currentProgram.getListing();
    Function f=currentProgram.getFunctionManager().getFunctionAt(toAddr(0x1018973a0L));
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round224_handle_388.txt"))){
      Instruction inst=listing.getInstructionAt(f.getEntryPoint());
      while(inst!=null && f.getBody().contains(inst.getAddress())){
        String s=inst.toString();
        if(s.contains("#0x388") || s.contains("#0x430") || s.contains("#0x438") || s.contains("#0x440")){
          out.println(inst.getAddress()+"\t"+s);
        }
        inst=inst.getNext();
      }
    }
    println("Wrote /tmp/ghidra_round224_handle_388.txt");
  }
}
