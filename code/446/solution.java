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
        int limit = 10000001, mod = 1000000007;
        boolean[] composite = new boolean[limit + 1];
        for (int i = 2; i * i <= limit; i++)
            if (!composite[i])
                for (int j = i * i; j <= limit; j += i) composite[j] = true;
        long[] rest = new long[limit + 1];
        int[] product = new int[limit + 1];
        for (int i = 0; i <= limit; i++) {
            rest[i] = ((long) i * i + 1) >> (i & 1);
            product[i] = 1;
        }
        for (int p = 5; p <= limit; p += 4) {
            if (composite[p]) continue;
            int a = 2, root;
            do {
                root = (int) power(a++, (p - 1) / 4, p);
            } while (root == 1 || root == p - 1);
            // Exactly two residue classes solve i^2 + 1 = 0 modulo p.
            for (int j = 0; j < 2; j++) {
                int start = j == 0 ? root : p - root;
                for (int i = start; i <= limit; i += p) {
                    long factor = p;
                    rest[i] /= p;
                    while (rest[i] % p == 0) {
                        factor *= p;
                        rest[i] /= p;
                    }
                    product[i] = (int) (product[i] * ((factor + 1) % mod) % mod);
                }
            }
        }
        for (int i = 0; i <= limit; i++)
            if (rest[i] > 1)
                product[i] = (int) (product[i] * ((rest[i] + 1) % mod) % mod);

        long sum = 0;
        for (int n = 1; n < limit; n++) {
            long term = (long) product[n - 1] * product[n + 1] % mod;
            long square = (long) n * n % mod;
            sum += term * (n % 2 == 0 ? 5 : 1) - square * square % mod - 4;
        }
        System.out.println((sum % mod + mod) % mod);
    }
}
