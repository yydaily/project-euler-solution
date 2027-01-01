import java.util.*;
class Solver {
    static final long mod = 1000000007;

    static boolean prime(int p) {
        for (int d = 2; d*d <= p; ++d)
            if (p%d == 0) return false;
        return true;
    }

    static long total(int n) {
        int p = n+1;
        while (p <= 32 || !prime(p)) p += n;
        int[] inv = new int[p];
        inv[1] = 1;
        for (int i = 2; i < p; ++i) inv[i] = p - (p/i)*inv[p%i]%p;

        List<int[]> roots = new ArrayList<>();
        for (int x = 2; x < p; ++x) {
            // Inverse roots give the same grouping of chords.
            if (x >= inv[x]) continue;
            int[] z = new int[n];
            z[0] = 1;
            int order = 1, v = x;
            while (order < n && v != 1) {
                z[order++] = v;
                v = v*x%p;
            }
            if (order == n && v == 1) roots.add(z);
        }

        long[] hits = new long[n+1];
        for (int d = 2; d <= n/2; ++d) {
            int r = roots.size();
            int[][] f = new int[n][r];
            for (int t = 0; t < r; ++t) {
                int[] z = roots.get(t);
                for (int i = 1; i < n; ++i)
                    if (i != d) f[i][t] = (1+p-z[i])*inv[(z[d]+p-z[i])%p]%p;
            }
            Map<String, Integer> groups = new HashMap<>();
            for (int i = 1; i < d; ++i) {
                for (int j = d+1; j < n; ++j) {
                    char[] key = new char[r];
                    for (int t = 0; t < r; ++t) key[t] = (char)(f[i][t]*f[j][t]%p);
                    groups.merge(new String(key), 1, Integer::sum);
                }
            }
            for (int count : groups.values()) hits[count+1] += 2*d == n ? n/2 : n;
        }

        long[] fact = new long[n];
        fact[0] = 1;
        for (int i = 1; i < n; ++i) fact[i] = fact[i-1]*i%mod;
        long result = 0;
        for (int k = 2; k <= n/2; ++k) {
            long choose = k, weight = 0;
            for (int s = 2; s <= k; ++s) {
                choose = choose*(k-s+1)/s;
                long ways = (1L << (s-1))*fact[n-s-1]%mod;
                long term = ways*choose%mod*(s-1)%mod;
                weight += s%2 == 0 ? term : -term;
            }
            result = (result + (hits[k]/k)*(weight%mod))%mod;
        }
        return (result+mod)%mod;
    }

    static long solve() {
        long answer = 0;
        for (int n = 3; n <= 60; ++n) answer += total(n);
        return answer%mod;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
