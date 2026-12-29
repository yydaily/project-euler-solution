class Solver {
    // Extended Euclidean algorithm for coprime a and m.
    static long inverse(long a, long m) {
        long b = m, x = 1, y = 0;
        while (b != 0) {
            long q = a / b;
            long r = a - q * b, next = x - q * y;
            a = b;
            b = r;
            x = y;
            y = next;
        }
        return (x % m + m) % m;
    }

    public static void main(String[] args) {
        final int last = 1_000_003; // First prime above one million.
        boolean[] composite = new boolean[last / 2 + 1];
        for (int p = 3; p * p <= last; p += 2)
            if (!composite[p / 2])
                for (int n = p * p; n <= last; n += 2 * p)
                    composite[n / 2] = true;

        long[] table = new long[1000];
        for (int r = 1; r < 1000; r += 2)
            if (r % 5 != 0)
                table[r] = inverse(r, 1000);

        int p1 = 5;
        long total = 0, scale = 10;
        for (int p2 = 7; p2 <= last; p2 += 2) {
            if (composite[p2 / 2])
                continue;
            while (scale <= p1)
                scale *= 10;
            // 1 - p2*x*(2 - p2*x) = (1 - p2*x)^2 is divisible by 10^6.
            long x = table[p2 % 1000];
            long inv = x * (2 - p2 * x) % scale;
            if (inv < 0)
                inv += scale;
            total += (p1 * inv % scale) * p2;
            p1 = p2;
        }
        System.out.println(total);
    }
}
