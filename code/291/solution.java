class Solver {
    static long power(long base, int exponent, int p) {
        long result = 1;
        while (exponent > 0) {
            if (exponent % 2 == 1)
                result = result * base % p;
            base = base * base % p;
            exponent /= 2;
        }
        return result;
    }

    static int countPrimes(long limit) {
        int last = ((int) Math.sqrt(2 * limit - 3) - 1) / 2;
        int bound = (int) Math.sqrt(limit - 1);
        boolean[] composite = new boolean[bound / 2 + 1], excluded = new boolean[last + 1];
        for (int p = 3; p * p <= bound; p += 2)
            if (!composite[p / 2])
                for (int j = p * p; j <= bound; j += 2 * p)
                    composite[j / 2] = true;

        int count = last;
        for (int p = 5; p <= bound; p += 4) {
            if (composite[p / 2])
                continue;
            int base = 2, root;
            do {
                root = (int) power(base++, (p - 1) / 4, p);
            } while (root == 1 || root == p - 1);

            // Solve 2*n + 1 = +/- root modulo p. Keep the prime itself.
            int first = (root - 1 + (root % 2 == 0 ? p : 0)) / 2;
            for (int start : new int[]{first, p - 1 - first}) {
                if (2L * start * (start + 1) + 1 == p)
                    start += p;
                for (int i = start; i <= last; i += p) {
                    if (!excluded[i]) {
                        excluded[i] = true;
                        --count;
                    }
                }
            }
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(countPrimes(5000000000000000L));
    }
}
