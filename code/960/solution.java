class Solver {
    static final long MOD = 1000000007;

    static long power(int base, int exponent) {
        long value = 1;
        for (int i = 0; i < exponent; ++i)
            value = value * base % MOD;
        return value;
    }

    static long solve(int n) {
        long[] choose = new long[n+1];
        choose[0] = 1;
        for (int i = 1; i <= n; ++i)
            for (int j = i; j >= 1; --j)
                choose[j] = (choose[j]+choose[j-1]) % MOD;

        long sum = 0;
        for (int k = 1; k <= n/2; ++k) {
            long edges = choose[k] * power(k, k-1) % MOD;
            edges = edges * power(n-k, n-k-1) % MOD;
            if (2*k == n) edges = edges * 500000004 % MOD;
            sum = (sum + k*edges) % MOD;
        }
        for (int i = 2; i < n; ++i) sum = sum*i % MOD;
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(solve(100));
    }
}
