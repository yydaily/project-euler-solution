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
        boolean[] composite = new boolean[last + 1];
        for (int p = 2; p * p <= last; p++)
            if (!composite[p])
                for (int n = p * p; n <= last; n += p)
                    composite[n] = true;

        int p1 = 5;
        long total = 0, scale = 10;
        for (int p2 = 7; p2 <= last; p2++) {
            if (composite[p2])
                continue;
            while (scale <= p1)
                scale *= 10;
            long prefix = (p2 - p1) * inverse(scale, p2) % p2;
            total += prefix * scale + p1;
            p1 = p2;
        }
        System.out.println(total);
    }
}
