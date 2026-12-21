import java.util.*;
class Solver {
    static final long mod = 1001001011;

    static long count(Map<Integer, Long> hist, int k, boolean exact) {
        TreeMap<Integer, Long> dist = new TreeMap<>();
        dist.put(0, 1L);
        for (int i = 0; i < k/2; ++i) {
            TreeMap<Integer, Long> next = new TreeMap<>();
            for (var a : hist.entrySet()) {
                for (var b : dist.entrySet()) {
                    int x = a.getKey()+b.getKey();
                    long v = a.getValue()*b.getValue();
                    next.put(x, (next.getOrDefault(x, 0L)+v) % mod);
                }
            }
            dist = next;
        }
        int size = dist.size(), pos = 0;
        int[] keys = new int[size];
        long[] freq = new long[size], pref = new long[size+1];
        for (var e : dist.entrySet()) {
            keys[pos] = e.getKey();
            freq[pos] = e.getValue();
            pref[pos+1] = (pref[pos]+freq[pos]) % mod;
            ++pos;
        }

        long total = 0;
        for (var e : hist.entrySet()) {
            int z = e.getKey(), j = size;
            long f = e.getValue();
            long pairs = 0;
            for (int i = 0; i < size; ++i) {
                int need = -z-keys[i];
                while (j > 0 && keys[j-1] >= need) --j;
                long ways = pref[j];
                if (exact) ways = j < size && keys[j] == need ? freq[j] : 0;
                pairs = (pairs + ways*freq[i]) % mod;
            }
            total = (total + f*pairs) % mod;
        }
        return total;
    }

    static long solve(int n, int k) {
        int scale = 1 << n;
        Map<Integer, Long> all = new HashMap<>(), cold = new HashMap<>();
        int[] high = {scale, -scale}, low = high;
        for (int size = 2; size <= n; ++size) {
            int half = high.length;
            int[] u = new int[2*half], d = new int[2*half];
            for (int w = 0; w < 2*half; ++w) {
                int a = high[w%half], b = low[w/2];
                if (a < b) {
                    int step = scale;
                    while ((a & -step)+step >= b) step /= 2;
                    a = b = (a & -step)+step;
                    if (size == n) cold.merge(a, 1L, Long::sum);
                }
                u[w] = a;
                d[w] = b;
                if (size == n) all.merge(a, 1L, Long::sum);
            }
            high = u;
            low = d;
        }
        return (count(all, k, false) + count(cold, k, true)) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(20, 7));
    }
}
