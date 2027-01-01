import java.util.*;
class Solver {
    static final long mod = 1000000007;

    static long solve(int n) {
        long[] need = new long[n+1];
        List<Long> masks = new ArrayList<>(), weights = new ArrayList<>();
        masks.add(0L);
        weights.add(1L);
        int[] smooth = new int[n+1];
        Arrays.fill(smooth,1);
        List<Integer> large = new ArrayList<>();
        boolean[] composite = new boolean[n+1];
        int[] positions = new int[n+1];
        List<Integer> strides = new ArrayList<>();
        strides.add(1);
        long bit = 1;
        for (int p = 2; p <= n; ++p) {
            if (composite[p]) continue;
            for (int j = p*p; j <= n; j += p) composite[j] = true;
            if (p*p > n) {
                large.add(p);
                for (int j = p; j <= n; j += p) smooth[j] = 0;
                continue;
            }
            int size = masks.size(), start = 0;
            for (int power = p; power <= n; power *= p) {
                for (int j = power; j <= n; j += power) {
                    need[j] |= bit;
                    positions[j] += size;
                }
                for (int i = start; i < start+size; ++i) {
                    masks.add(masks.get(i) | bit);
                    weights.add(weights.get(i)*p%mod);
                    weights.set(i,weights.get(i)*(mod+1-p)%mod);
                }
                start += size;
                bit *= 2;
            }
            strides.add(masks.size());
        }

        long[] two = new long[n+1];
        two[0] = 1;
        for (int i = 1; i <= n; ++i) two[i] = two[i-1]*2%mod;

        // Prefix sums over exponent vectors give the smooth counts.
        int size = masks.size();
        int[] counts = new int[size];
        for (int i = 1; i <= n; ++i) counts[positions[i]] += smooth[i];
        for (int j = 1; j < strides.size(); ++j) {
            int step = strides.get(j-1), block = strides.get(j);
            for (int base = 0; base < size; base += block)
                for (int i = base+step; i < base+block; ++i)
                    counts[i] += counts[i-step];
        }

        int limit = large.isEmpty() ? 0 : n/large.get(0);
        long[][] factors = new long[limit+1][limit+1];
        for (long[] row : factors) Arrays.fill(row, 1);
        for (int p : large) {
            int q = n/p;
            for (int k = 1; k <= q; ++k) {
                long factor = (1+p*(two[k]-1))%mod;
                factors[q][k] = factors[q][k]*factor%mod;
            }
        }
        long total = 0;
        for (int t = 0; t < size; ++t) {
            long value = weights.get(t)*two[counts[t]]%mod;
            int seen = 0;
            for (int q = 1; q <= limit; ++q) {
                if ((need[q] & ~masks.get(t)) == 0) ++seen;
                value = value*factors[q][seen]%mod;
            }
            total = (total+value)%mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(800));
    }
}
