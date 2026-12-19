import java.util.*;

class Solver {
    static long solve(int n) {
        int root = (int) Math.sqrt(n);
        int[] factor = new int[n + 1], base = new int[n + 1];
        int[] price = new int[n + 1], owner = new int[n + 1];
        int[] row = new int[root + 1];
        int[][] gain = new int[root + 1][];
        List<Integer> small = new ArrayList<>(), large = new ArrayList<>();
        long total = 1;
        for (int p = 2; p <= n; ++p) {
            if (factor[p] != 0) continue;
            for (int x = p; x <= n; x += p) factor[x] = p;
            int power = p;
            while (power <= n / p) power *= p;
            base[p] = power;
            total += power;
            if (p <= root) small.add(p);
            else large.add(p);
        }

        // Columns are large primes. Each row also has a private zero-gain column.
        for (int p : small) {
            gain[p] = new int[n / p + 1];
            for (int q : large) {
                if (q > n / p) break;
                int x = p * q;
                while (x <= n / p) x *= p;
                gain[p][q] = Math.max(0, x - base[p] - q);
                row[p] = Math.max(row[p], gain[p][q]);
            }
        }

        // Store slack + 1, reserving 0 for unseen and -1 for visited columns.
        int[] parent = new int[n + 1], slack = new int[n + 1];
        for (int p : small) {
            owner[0] = p;
            List<Integer> seen = new ArrayList<>(), active = new ArrayList<>();
            int j = 0;
            do {
                seen.add(j);
                slack[j] = -1;
                int i = owner[j];
                for (int q = i; q < gain[i].length; ++q) {
                    if (q != i && gain[i][q] == 0) continue;
                    if (slack[q] < 0) continue;
                    int gap = row[i] + price[q] - gain[i][q];
                    if (slack[q] == 0 || gap + 1 < slack[q]) {
                        if (slack[q] == 0) active.add(q);
                        slack[q] = gap + 1;
                        parent[q] = j;
                    }
                }
                int delta = n + 1;
                for (int q : active) {
                    if (slack[q] > 0 && slack[q] - 1 < delta) {
                        delta = slack[q] - 1;
                        j = q;
                    }
                }
                for (int q : seen) {
                    row[owner[q]] -= delta;
                    price[q] += delta;
                }
                for (int q : active) {
                    if (slack[q] > 0) slack[q] -= delta;
                }
            } while (owner[j] != 0);
            while (j != 0) {
                owner[j] = owner[parent[j]];
                j = parent[j];
            }
            for (int q : active) slack[q] = 0;
        }

        // Check the matching's upper bound against every integer, even multi-prime ones.
        for (int p : small) price[p] = row[p];
        long upper = 1;
        for (int p = 2; p <= n; ++p) {
            if (owner[p] != 0) total += gain[owner[p]][p];
            upper += base[p] + price[p];
            int budget = 0;
            for (int t = p; t > 1; ) {
                int q = factor[t];
                budget += base[q] + price[q];
                while (t % q == 0) t /= q;
            }
            if (budget < p) throw new IllegalStateException("Insufficient budget");
        }
        if (total != upper) throw new IllegalStateException("Uncertified matching");
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(200000));
    }
}
