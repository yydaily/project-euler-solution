import java.util.Arrays;

class Solver {
    static final long MOD = 1000000000;
    // f(1)..f(9), and x^9 reduced modulo (x^6-2x^3-x^2+1)(x-1)^2(x-2).
    static final int[] INITIAL = {0, 0, 0, 2, 7, 19, 47, 108, 236};
    static final int[] REDUCE = {2, -5, 2, 0, 6, -7, 4, -5, 4};

    static long[] multiply(long[] a, long[] b) {
        long[] c = new long[17];
        for (int i = 0; i < 9; ++i)
            for (int j = 0; j < 9; ++j)
                c[i+j] = (c[i+j] + a[i]*b[j]) % MOD;
        for (int i = 16; i >= 9; --i)
            for (int j = 0; j < 9; ++j)
                c[i-9+j] = (c[i-9+j] + c[i]*REDUCE[j]) % MOD;
        return Arrays.copyOf(c, 9);
    }

    static long solve(long n) {
        long[] result = new long[9], power = new long[9];
        result[0] = power[1] = 1;
        for (long e = n-1; e > 0; e /= 2) {
            if (e % 2 == 1) result = multiply(result, power);
            power = multiply(power, power);
        }
        long sum = 0;
        for (int i = 0; i < 9; ++i) sum += result[i] * INITIAL[i];
        return (sum % MOD + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.printf("%09d%n", solve(1000000000000000000L));
    }
}
