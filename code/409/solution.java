class Solver {
    static final long MOD = 1000000007;

    static long power(long x, long n) {
        long v = 1;
        for (; n > 0; n >>= 1) {
            if ((n & 1) != 0) v = v * x % MOD;
            x = x * x % MOD;
        }
        return v;
    }

    static long winning(int n) {
        long q = power(2, n);
        long common = 1, positive = 1, weighted = 1;
        for (int i = 2; i <= n; i += 2) {
            common = common * (q + MOD - i) % MOD;
            positive = positive * (q + MOD - i + 1) % MOD;
            weighted = weighted * (MOD + 1 - i) % MOD;
        }
        if (n % 2 != 0) {
            positive = positive * (q + MOD - n) % MOD;
            weighted = (MOD - weighted) * n % MOD;
        }
        long factor = (q - 1) * power(q, MOD - 2) % MOD;
        return factor * common % MOD * (positive + MOD - weighted) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(winning(10000000));
    }
}
