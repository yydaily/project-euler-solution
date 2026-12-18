import java.util.ArrayList;
import java.util.List;

class Solver {
    public static void main(String[] args) {
        long remaining = 1_000_000_000L - 1, total = 0;
        // Number of nodes of cost d in the infinite binary tree.
        List<Long> ways = new ArrayList<>();
        ways.add(1L);
        for (int d = 0; remaining > 0; d++) {
            if (d > 0) ways.add(ways.get(d - 1) + (d >= 4 ? ways.get(d - 4) : 0));
            long take = Math.min(remaining, ways.get(d));
            total += take * (d + 5);
            remaining -= take;
        }
        System.out.println(total);
    }
}
