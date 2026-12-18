class Solver {
    static int divisorCount(long value) {
        int result = 1;
        for (long p = 2; p * p <= value; p = (p == 2 ? 3 : p + 2)) {
            int exponent = 0;
            while (value % p == 0) {
                value /= p;
                ++exponent;
            }
            result *= exponent + 1;
        }
        return value > 1 ? 2 * result : result;
    }

    public static void main(String[] args) {
        int total = 0;
        long scale = 1;
        for (int n = 1; n <= 9; ++n) {
            scale *= 10;
            long two = 1;
            for (int i = 0; i <= n; ++i, two *= 2) {
                long five = 1;
                for (int j = 0; j <= n; ++j, five *= 5) {
                    long rest = scale / (two * five);
                    // Coprime parts are {1, 2^i * 5^j} or {2^i, 5^j}.
                    total += divisorCount(rest * (1 + two * five));
                    if (i > 0 && j > 0) total += divisorCount(rest * (two + five));
                }
            }
        }
        System.out.println(total);
    }
}
