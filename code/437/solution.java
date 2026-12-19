class Solver {
    static boolean bothOne(int p, int e) {
        // X^e = F_e * X + F_(e-1) modulo X^2-X-1.
        long a = 0, b = 1;
        int bit = 1;
        while (bit <= e / 2) bit <<= 1;
        for (; bit > 0; bit >>= 1) {
            long c = a * (2 * b + p - a) % p;
            long d = (a * a + b * b) % p;
            if ((bit & e) == 0) {
                a = c;
                b = d;
            } else {
                a = d;
                b = (c + d) % p;
            }
        }
        return a == 0 && b == 1;
    }

    public static void main(String[] args) {
        int limit = 100000000;
        boolean[] composite = new boolean[limit / 2];
        short[] factor = new short[limit / 2];
        for (int p = 3; p * p < limit; p += 2) {
            if (composite[p / 2]) continue;
            for (int j = p * p; j < limit; j += 2 * p) composite[j / 2] = true;
            for (int j = p * p; j < limit / 2; j += 2 * p) factor[j] = (short) p;
        }
        long total = 5; // The repeated root modulo 5 is primitive.
        for (int p = 11; p < limit; p += 2) {
            if (composite[p / 2] || (p % 5 != 1 && p % 5 != 4)) continue;
            int rest = (p - 1) / 2;
            if (p % 4 == 1 && bothOne(p, rest)) continue;
            while (rest % 2 == 0) rest /= 2;
            while (rest > 1) {
                int q = factor[rest] == 0 ? rest : factor[rest];
                if (bothOne(p, (p - 1) / q)) break;
                do { rest /= q; } while (rest % q == 0);
            }
            if (rest == 1) total += p;
        }
        System.out.println(total);
    }
}
