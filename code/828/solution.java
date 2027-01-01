import java.io.IOException;
import java.nio.file.*;
import java.util.*;
class Solver {
    static int score(int[] row) {
        if (row[0] <= 0) return 0;
        int[] cost = new int[64];
        List<Set<Integer>> values = new ArrayList<>();
        List<Integer> order = new ArrayList<>();
        values.add(new HashSet<>());
        for (int m = 1; m < 64; ++m) {
            order.add(m);
            values.add(new HashSet<>());
            for (int i = 0; i < 6; ++i) {
                if ((m & (1 << i)) != 0) cost[m] += row[i+1];
                if (m == (1 << i)) values.get(m).add(row[i+1]);
            }
        }
        order.sort(Comparator.comparingInt(m -> cost[m]));
        for (int m : order) {
            Set<Integer> out = values.get(m);
            for (int a = (m-1)&m; a > 0; a = (a-1)&m) {
                int b = m ^ a;
                if (a > b) continue;
                if (m == 63) {
                    int left = values.get(a).size() <= values.get(b).size() ? a : b;
                    Set<Integer> other = values.get(m ^ left);
                    int target = row[0];
                    for (int x : values.get(left)) {
                        if (other.contains(target-x) || other.contains(x-target) || other.contains(target+x)
                                || (target%x == 0 && other.contains(target/x))
                                || (x%target == 0 && other.contains(x/target))
                                || (x <= Integer.MAX_VALUE/target && other.contains(x*target)))
                            return cost[m];
                    }
                    continue;
                }
                for (int x : values.get(a)) for (int y : values.get(b)) {
                    int hi = Math.max(x,y), lo = Math.min(x,y);
                    out.add(x+y);
                    out.add(x*y);
                    if (hi > lo) out.add(hi-lo);
                    if (hi % lo == 0) out.add(hi/lo);
                }
            }
            if (out.contains(row[0])) return cost[m];
        }
        return 0;
    }

    static long solve() throws IOException {
        long total = 0, weight = 1, mod = 1005075251;
        for (String line : Files.readAllLines(Paths.get("data"))) {
            int[] row = Arrays.stream(line.split("[:,]")).mapToInt(Integer::parseInt).toArray();
            weight = weight*3 % mod;
            total = (total + weight*score(row)) % mod;
        }
        return total;
    }

    public static void main(String[] args) throws IOException {
        System.out.println(solve());
    }
}
