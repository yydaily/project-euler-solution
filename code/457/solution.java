class Solver {
    static long power(long a, long e, long mod) {
        long r = 1;
        for (; e > 0; e >>= 1) {
            if ((e & 1) != 0) r = r * a % mod;
            a = a * a % mod;
        }
        return r;
    }

    // Tonelli-Shanks for the nonzero square 13 modulo p.
    static long root13(long p) {
        long q = p - 1;
        int s = 0;
        while (q % 2 == 0) {
            q /= 2;
            s++;
        }
        long r = power(13, (q + 1) / 2, p);
        if (s == 1) return r;
        long z = 2;
        while (power(z, (p - 1) / 2, p) == 1) z++;
        long c = power(z, q, p), t = power(13, q, p);
        while (t != 1) {
            int i = 0;
            for (long v = t; v != 1; v = v * v % p) i++;
            long b = power(c, 1 << (s - i - 1), p);
            r = r * b % p;
            c = b * b % p;
            t = t * c % p;
            s = i;
        }
        return r;
    }

    static long least(long p) {
        long a = p % 13;
        if (a != 1 && a != 3 && a != 4 && a != 9 && a != 10 && a != 12) return 0;
        long r = root13(p);
        long x = (3 + r) * ((p + 1) / 2) % p;
        long delta = -((x * x - 3 * x - 1) / p) * power(r, p - 2, p) % p;
        x += p * ((delta + p) % p);
        long other = (3 - x + p * p) % (p * p);
        return x < other ? x : other;
    }

    public static void main(String[] args) {
        int limit = 10000000;
        boolean[] composite = new boolean[limit + 1];
        for (int i = 2; i * i <= limit; i++)
            if (!composite[i])
                for (int j = i * i; j <= limit; j += i) composite[j] = true;
        long sum = 0;
        for (int p = 3; p <= limit; p += 2)
            if (!composite[p]) sum += least(p);
        System.out.println(sum);
    }
}
