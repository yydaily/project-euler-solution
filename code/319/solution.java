import java.util.HashMap;

class Solver {
    static final long MOD = 1000000000;
    static final int CUTOFF = 500000;
    static final long[] prefix = new long[CUTOFF + 1];
    static final HashMap<Long, Long> memo = new HashMap<>();

    static void prepare() {
        if (prefix[1] != 0) return;
        long two = 1, three = 1;
        for (int i = 1; i <= CUTOFF; ++i) {
            two = 2 * two % MOD;
            three = 3 * three % MOD;
            long fresh = ((prefix[i] + three - two) % MOD + MOD) % MOD;
            for (int j = i + i; j <= CUTOFF; j += i) prefix[j] -= fresh;
            prefix[i] = (prefix[i - 1] + fresh) % MOD;
        }
    }

    static long power(long a, long n, long mod) {
        long result = 1;
        while (n > 0) {
            if (n % 2 == 1) result = result * a % mod;
            a = a * a % mod;
            n /= 2;
        }
        return result;
    }

    static long total(long n) {
        if (n <= CUTOFF) return prefix[(int) n];
        if (memo.containsKey(n)) return memo.get(n);
        // Divide the odd-base geometric sum before reducing modulo MOD.
        long result = (power(3, n + 1, 2 * MOD) + 1) / 2 - power(2, n + 1, MOD);
        // For k > root, count multiples of d by floor(n/d) - root.
        long root = (long) Math.sqrt(n);
        result -= n - root;  // d = 1, U(1) = 1.
        long previous = 1;
        for (long d = 2; d <= root; ++d) {
            long q = n / d;
            long current = d <= CUTOFF ? prefix[(int) d] : total(d);
            long head = q <= CUTOFF ? prefix[(int) q] : total(q);
            result = (result - head - (q - root) * (current - previous)) % MOD;
            previous = current;
        }
        result = (result + MOD) % MOD;
        memo.put(n, result);
        return result;
    }

    static long solve(long limit) {
        prepare();
        return total(limit);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000L));
    }
}
