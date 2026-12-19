class Solver {
    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) r = r * a % mod;
            a = a * a % mod;
        }
        return r;
    }

    public static void main(String[] args) {
        int[] seed = new int[10000];
        for (int n = 0; n < 10000; n++) {
            int x = 0;
            while (true) {
                int y = (int) power(n, x + 10000, 10000);
                if (y == x) break;
                x = y;
            }
            seed[n] = x;
        }

        long sum = 0;
        for (int n = 2; n <= 1000000; n++) {
            if (n % 10 == 0) continue;
            long x = seed[n % 10000];
            // One extra digit is determined by the preceding digits.
            for (long m = 10000; m < 1000000000; m *= 10)
                x = power(n, x + m, 10 * m);
            sum += x;
        }
        System.out.println(sum);
    }
}
