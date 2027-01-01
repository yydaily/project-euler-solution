import java.util.*;
class Solver {
    static final long mod = 1000000007;
    static final int period = 15625000;

    // Extract digits from the units place up to the first pivot.
    static long delta(long x, int width) {
        int[] d = new int[11];
        for (int i = 0; i < width; ++i) {
            d[i] = (int)(x % 10);
            x /= 10;
            if (i == 0 || d[i] >= d[i-1]) continue;
            int j = 0;
            while (d[j] <= d[i]) ++j;
            long diff = d[j] - d[i];
            int pivot = d[i];
            for (int k = 0; k < i; ++k)
                diff = diff*10 + (k == j ? pivot : d[k]) - d[i-1-k];
            return diff;
        }
        return -1;
    }

    static long residues(long x, long n) {
        Map<Long, Integer> seen = new HashMap<>();
        List<Long> prefix = new ArrayList<>();
        prefix.add(0L);
        int count = 0;
        while (count < n && !seen.containsKey(x)) {
            seen.put(x, count++);
            prefix.add((prefix.get(count-1) + x) % mod);
            x = (x*x + 2) % mod;
        }
        if (count == n) return prefix.get(count);
        int start = seen.get(x), len = count - start;
        long cycles = (n - start) / len;
        int rem = (int)((n - start) % len);
        return (prefix.get(start+rem) + cycles % mod * (prefix.get(count) - prefix.get(start))) % mod;
    }

    static long solve(long n) {
        long total = 0, x = 0;
        for (int i = 1; i <= 5 && i <= n; ++i) {
            x = x*x + 2;
            int width = 1;
            for (long t = x; t >= 10; t /= 10) ++width;
            long diff = delta(x, width);
            if (diff >= 0) total += x + diff;
        }
        if (n <= 5) return total;
        n -= 5;
        total += residues((x*x + 2) % mod, n);
        final int span = 5000;
        final long base = 1000000, highMod = 100000;
        int rem = (int)(n % period), blocks = rem/span, extra = rem%span;
        long high = x/base, low = x%base, a = 1, b = 0;
        long fixed = 0, partial = 0;
        List<long[]> pending = new ArrayList<>();
        for (int i = 1; i <= span; ++i) {
            // The high digits are a*initial_high+b modulo highMod.
            long square = low*low+2;
            a = 2*low*a % highMod;
            b = (2*low*b + square/base) % highMod;
            low = square%base;
            long diff = delta(low, 6);
            if (diff < 0) pending.add(new long[]{i, low, a, b});
            else fixed += diff;
            if (i == extra) partial = fixed;
        }
        if (low != x%base) throw new AssertionError("invalid low period");
        long block = fixed*(period/span);
        partial += fixed*blocks;
        for (int j = 0; j < period/span; ++j) {
            for (long[] row : pending) {
                long h = (row[2]*high + row[3]) % highMod;
                long diff = delta(h*base+row[1], 11);
                if (diff < 0) throw new AssertionError("unresolved pivot");
                block += diff;
                if (j < blocks || (j == blocks && row[0] <= extra)) partial += diff;
            }
            high = (a*high+b) % highMod;
        }
        if (high != x/base) throw new AssertionError("invalid period");
        return (total + mod + (n / period) % mod * (block % mod) + partial) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000000000L));
    }
}
