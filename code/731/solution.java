class Solver {
    static long multiply(long a, long b, long mod) {
        long result = 0;
        for (; b > 0; b >>= 1) {
            if ((b & 1) != 0) result = (result + a) % mod;
            a = 2 * a % mod;
        }
        return result;
    }

    static long digits(long n) {
        long end = n + 9, total = 0, remainder = 0, d = 3;
        for (; d <= end; d *= 3) {
            long exponent = end - d;
            int width = exponent < 10 ? (int) exponent : 10;
            long x = 1, base = 10 % d;
            for (long e = exponent - width; e > 0; e >>= 1) {
                if ((e & 1) != 0) x = multiply(x, base, d);
                base = multiply(base, base, d);
            }
            long block = 0;
            for (int j = 0; j < width; ++j) {
                x *= 10;
                block = 10 * block + x / d;
                x %= d;
            }
            total += block;
            remainder = 3 * remainder + x;
        }
        return (total + remainder / (d / 3)) % 10000000000L;
    }

    public static void main(String[] args) {
        System.out.printf("%010d%n", digits(10000000000000000L));
    }
}
