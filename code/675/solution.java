class Solver {
    static final long MOD = 1000000087;

    static long solve(int n) {
        int[] num = new int[n+1], den = new int[n+1];
        boolean[] seen = new boolean[n+1];
        java.util.Arrays.fill(num, 1);
        java.util.Arrays.fill(den, 1);
        for (int p = 2; p <= n; ++p) {
            if (seen[p]) continue;
            long factor = 1;
            for (int i = p; i <= n; i += p) {
                seen[i] = true;
                den[i] = (int)(den[i] * factor % MOD);
                for (int j = i; j % p == 0; j /= p) factor += 2;
                num[i] = (int)(num[i] * factor % MOD);
            }
        }
        long product = 1, denominator = 1, total = 0;
        for (int i = 2; i <= n; ++i) {
            product = product * num[i] % MOD;
            denominator = denominator * den[i] % MOD;
            total = (total * den[i] + product) % MOD;
        }
        // The modulus is prime; invert the common denominator just once.
        for (long e = MOD-2; e > 0; e /= 2) {
            if (e % 2 == 1) total = total * denominator % MOD;
            denominator = denominator * denominator % MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
