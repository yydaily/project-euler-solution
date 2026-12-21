class Solver {
    static final long mod = 1000062031;

    static long power(long e) {
        long a = 2, result = 1;
        while (e > 0) {
            if (e % 2 == 1) result = result * a % mod;
            a = a * a % mod;
            e /= 2;
        }
        return result;
    }

    static long solve() {
        final long k = 1000000000000000031L, t = 100000000000031L;
        final int r = 62;
        long[] row = new long[r+1];
        row[0] = 1;
        for (int i = 1; i <= r; ++i)
            for (int j = i; j >= 1; --j) row[j] += row[j-1];

        long number = 0, sum = 0, higher = 0;
        for (int j = r; j >= 0; --j) {
            for (int b = 62; b >= 0; --b) {
                if (((row[j] >> b) & 1) == 0) continue;
                long i = j*t + b;
                long bit = power(i);
                number = (number + bit) % mod;
                sum = (sum + (k-i-2*higher) % mod * bit) % mod;
                ++higher;
            }
        }
        long correction = (2*higher-k-2) % mod;
        return ((power(k)+1) * sum % mod + number * correction % mod + mod) % mod;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
