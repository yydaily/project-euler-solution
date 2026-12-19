class Solver {
    static long seat(long n, long position) {
        long b = 1, f = 2;
        while (f < n) {
            long next = f + b;
            b = f;
            f = next;
        }
        long r = n - position;
        long z = 0;
        // Compute the multiple of b without overflowing a signed 64-bit integer.
        for (long j = (r + 1) / 2; j > 0; j /= 2) {
            if (j % 2 == 1) z = (z + b) % n;
            b = (b + b) % n;
        }
        return r % 2 == 1 ? z : n - z;
    }

    public static void main(String[] args) {
        System.out.println(seat(99194853094755497L, 10000000000000000L));
    }
}
