import java.util.*;
class Solver {
    static final long MOD = 1234567891;
    static final Map<Long, Long> memo = new HashMap<>();
    static final long[] base = {0, 1, 1, 1, 2};

    static long cube(long x) {
        return x*x % MOD * x % MOD;
    }

    static long solve(long n) {
        if (n <= 4) return base[(int)n];
        if (memo.containsKey(n)) return memo.get(n);
        long k = n / 2;
        long a = solve(k-2), b = solve(k-1), c = solve(k);
        long d = solve(k+1), e = solve(k+2);
        long value;
        if (n % 2 == 1) {
            long left = e * cube(c) % MOD, right = b * cube(d) % MOD;
            value = k % 2 == 1 ? left - 2*right : right - 2*left;
        } else {
            long diff = e*b % MOD * b % MOD - a*d % MOD * d % MOD;
            value = c * diff;
            if (k % 2 == 1) value = -value;
        }
        value = (value % MOD + MOD) % MOD;
        memo.put(n, value);
        return value;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000003L));
    }
}
