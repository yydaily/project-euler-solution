class Solver {
    static long solve(int target) {
        int limit = (int)Math.sqrt(1e15-1);
        boolean[] composite = new boolean[limit/2+1];
        composite[0] = true;
        for (int p = 3; p*p <= limit; p += 2) {
            if (composite[p/2]) continue;
            for (int j = p*p; j <= limit; j += 2*p) composite[j/2] = true;
        }
        long total = 0;
        for (long p = 3; p <= limit; p += 2) {
            if (composite[(int)p/2]) continue;
            long square = p*p, rev = 0;
            for (long v = square; v > 0; v /= 10) rev = rev*10 + v%10;
            if (rev == square || (rev%10 != 1 && rev%10 != 9)) continue;
            long q = (long)Math.sqrt(rev);
            if (q*q == rev && !composite[(int)q/2]) {
                total += square;
                if (--target == 0) return total;
            }
        }
        throw new IllegalStateException("Increase square bound");
    }

    public static void main(String[] args) {
        System.out.println(solve(50));
    }
}
