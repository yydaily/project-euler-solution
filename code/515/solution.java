class Solver {
    static boolean[] sieve(int start, int length) {
        boolean[] composite = new boolean[length];
        for (int d = 2; d*d < start+length; d++) {
            int first = Math.max(d*d, (start+d-1)/d*d);
            for (int i = first-start; i < length; i += d) composite[i] = true;
        }
        return composite;
    }

    static long inverse(long x, long p) {
        long a = 1, b = 0, y = p;
        while (y != 0) {
            long q = x/y, r = x%y, next = a-q*b;
            x = y;
            y = r;
            a = b;
            b = next;
        }
        return a < 0 ? a+p : a;
    }

    static long solve(int start, int length, int k) {
        boolean[] composite = sieve(start, length);
        long total = 0;
        for (int i = 0; i < length; i++)
            if (!composite[i]) total += inverse(k-1, start+i);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000, 100000, 100000));
    }
}
