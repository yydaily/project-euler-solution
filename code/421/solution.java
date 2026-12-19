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
        boolean[] composite = new boolean[limit + 1];
        for (int i = 2; i * i <= limit; i++)
            if (!composite[i])
                for (int j = i * i; j <= limit; j += i) composite[j] = true;
        long sum = 0;
        for (int p = 2; p <= limit; p++)
            if (!composite[p]) sum += contribution(p, 100000000000L);
        System.out.println(sum);
    }
}
