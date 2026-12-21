import java.util.ArrayList;
import java.util.Arrays;

class Solver {
    static final long MOD = 1234567891;
    static class Pile {
        int age;
        final int[] row;
        Pile(int[] values) { row = values; }
    }

    static long solve(int n, long rounds) {
        ArrayList<Pile> piles = new ArrayList<>();
        int total = 0;
        for (int i = 2; i <= n; ++i) {
            int[] row = new int[32];
            int used = 0;
            int v = i;
            for (int p = 2; v > 1; ++p) {
                if (p*p > v) p = v;
                while (v%p == 0) {
                    row[used++] = p;
                    v /= p;
                    ++total;
                }
            }
            piles.add(new Pile(Arrays.copyOf(row, used)));
        }
        int cap = (int)Math.sqrt(2*total)+1;
        for (int t = 0; ; ++t) {
            if (t == rounds) {
                long sum = 0;
                for (Pile p : piles) {
                    long v = 1;
                    for (int i = p.age; i < p.row.length; ++i) v = v*p.row[i]%MOD;
                    sum = (sum+v)%MOD;
                }
                return sum;
            }
            int[] row = new int[piles.size()];
            int used = 0;
            ArrayList<Pile> next = new ArrayList<>();
            for (Pile p : piles) {
                row[used++] = p.row[p.age++];
                if (p.age < p.row.length) next.add(p);
            }
            Arrays.sort(row);
            next.add(new Pile(row));
            piles = next;
            int now = t+1;
            if (now < n || now%2048 != 0) continue;

            // Each slot k has k phases. Missing factors sort last.
            int[][] slots = new int[cap+1][cap];
            for (int[] s : slots) Arrays.fill(s, n+1);
            boolean stable = true;
            for (Pile p : piles) {
                if (p.row.length > cap) {
                    stable = false;
                    break;
                }
                for (int k = p.age+1; k <= p.row.length; ++k) slots[k][p.age] = p.row[k-1];
            }
            int last = 0;
            for (int k = 1; k <= cap; ++k) {
                int high = 0;
                for (int a = 0; a < k; ++a) {
                    if (slots[k][a] < last) stable = false;
                    high = Math.max(high, slots[k][a]);
                }
                last = high;
            }
            if (!stable) continue;
            long answer = 0;
            for (int age = 0; age < cap; ++age) {
                long v = 1;
                boolean active = false;
                for (int k = age+1; k <= cap; ++k) {
                    int phase = (int)(((now+age-rounds)%k+k)%k);
                    int p = slots[k][phase];
                    if (p > n) break;
                    v = v*p%MOD;
                    active = true;
                }
                if (active) answer += v;
            }
            return answer%MOD;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(10000, 10000000000000000L));
    }
}
