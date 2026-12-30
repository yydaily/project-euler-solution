class Solver {
    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) r = r * a % mod;
            a = a * a % mod;
        }
        return r;
    }

    static long contribution(long p, long n) {
        int d = 1;
        if (p % 3 == 1) d *= 3;
        if (p % 5 == 1) d *= 5;
        long g = 1;
        if (d > 1) {
            // Find an element of exact order d.
            for (long a = 2; ; a++) {
                g = power(a, (p - 1) / d, p);
                if (g != 1 && (d != 15 || (power(g, 3, p) != 1 && power(g, 5, p) != 1))) break;
            }
        }
        long count = 0, x = 1;
        for (int i = 0; i < d; i++) {
            count += (n + x) / p;
            x = x * g % p;
        }
        return count * p;
    }

    public static void main(String[] args) {
        int limit = 100000000;
        // Index i represents the odd number 2*i + 1.
        int size = (limit + 1) / 2;
        boolean[] composite = new boolean[size];
        for (int p = 3; p * p <= limit; p += 2)
            if (!composite[p / 2])
                for (int i = p * p / 2; i < size; i += p) composite[i] = true;
        long sum = contribution(2, 100000000000L);
        for (int p = 3; p <= limit; p += 2)
            if (!composite[p / 2]) sum += contribution(p, 100000000000L);
        System.out.println(sum);
    }
}
