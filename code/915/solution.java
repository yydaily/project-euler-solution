import java.util.HashMap;
import java.util.Map;

class Solver {
    static final long mod = 123456789;
    static long[] sums = new long[425];
    static Map<Long,Long> memo = new HashMap<>();

    static long nextTerm(long value, long m) {
        long x = (value + m - 1) % m;
        return (x*x % m * x + 2) % m;
    }

    static void prepare() {
        long[] outer = new long[33760];
        for (int i = 1; i <= 33759; ++i) outer[i] = nextTerm(outer[i-1],mod);
        if (outer[54] != outer[33759]) throw new IllegalStateException("outer period");
        long x = 0, atFour = 0;
        for (int i = 1; i <= 424; ++i) {
            x = nextTerm(x,33705);
            if (i == 4) atFour = x;
            long index = i <= 4 ? x : 54 + (x+33705-54) % 33705;
            sums[i] = (sums[i-1] + outer[(int)index]) % mod;
        }
        if (x != atFour) throw new IllegalStateException("inner period");
    }

    static long prefix(long n) {
        if (n <= 4) return sums[(int)n];
        long cycles = (n-4)/420;
        return (sums[4+(int)((n-4)%420)] + cycles*(sums[424]-sums[4])) % mod;
    }

    static long[] small = new long[0];

    static void prepareCounts(long n) {
        long split = 1;
        while (split*split*split < n) ++split;
        int bound = (int)(n/split);
        small = new long[bound+1];
        for (int k = 1; k <= bound; ++k) small[k] = k;
        for (int p = 2; p <= bound; ++p) {
            if (small[p] != p) continue;
            for (int k = p; k <= bound; k += p) small[k] -= small[k]/p;
        }
        // Extending the square to side k adds two copies of phi(k).
        for (int k = 2; k <= bound; ++k) small[k] = small[k-1] + 2*small[k];
    }

    static long coprime(long n) {
        if (n < small.length) return small[(int)n];
        Long cached = memo.get(n);
        if (cached != null) return cached;
        long count = n*n;
        for (long i = 2; i <= n; ) {
            long q = n/i, j = n/q;
            count -= (j-i+1)*coprime(q);
            i = j+1;
        }
        memo.put(n,count);
        return count;
    }

    static long solve(long n) {
        prepare();
        prepareCounts(n);
        long total = 0;
        for (long i = 1; i <= n; ) {
            long q = n/i, j = n/q;
            total = (total + coprime(q) % mod * (prefix(j)-prefix(i-1))) % mod;
            i = j+1;
        }
        return (total + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
