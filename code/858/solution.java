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
                for (int j = power; j <= n; j += power) need[j] |= bit;
                for (int i = start; i < start+size; ++i) {
                    masks.add(masks.get(i) | bit);
                    weights.add(weights.get(i)*p%mod);
                    weights.set(i,weights.get(i)*(mod+1-p)%mod);
                }
                start += size;
                bit *= 2;
            }
        }

        long[] two = new long[n+1];
        two[0] = 1;
        int[] prefix = new int[n+1];
        for (int i = 1; i <= n; ++i) two[i] = two[i-1]*2%mod;
        long total = 0;
        for (int t = 0; t < masks.size(); ++t) {
            long mask = masks.get(t);
            for (int i = 1; i <= n; ++i)
                prefix[i] = prefix[i-1] + ((need[i] & ~mask) == 0 ? smooth[i] : 0);
            long value = weights.get(t)*two[prefix[n]]%mod;
            for (int p : large) {
                long factor = (1+p*(two[prefix[n/p]]-1))%mod;
                value = value*factor%mod;
            }
            total = (total+value)%mod;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(800));
    }
}
