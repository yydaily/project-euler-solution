class Solver {
    static boolean pandigital(int n) {
        int mask = 0;
        while (n > 0) {
            int bit = 1 << (n % 10);
            if ((mask & bit) != 0)
                return false;
            mask |= bit;
            n /= 10;
        }
        return mask == 0x3fe;
    }

    static int leading(long lo, long hi) {
        while (hi >= 1_000_000_000) {
            lo /= 10;
            hi /= 10;
        }
        if (lo != hi)
            throw new ArithmeticException("Ambiguous leading digits");
        return (int) lo;
    }

    public static void main(String[] args) {
        int prev = 1, tail = 1;
        long prevLo = 1, lo = 1, prevHi = 1, hi = 1;
        for (int n = 3; ; n++) {
            int next = (prev + tail) % 1_000_000_000;
            prev = tail;
            tail = next;
            long nextLo = prevLo + lo, nextHi = prevHi + hi;
            prevLo = lo;
            prevHi = hi;
            lo = nextLo;
            hi = nextHi;
            // Keep both consecutive terms on the same decimal scale.
            if (hi >= 1_000_000_000_000_000_000L) {
                prevLo /= 10;
                lo /= 10;
                prevHi = (prevHi + 9) / 10;
                hi = (hi + 9) / 10;
            }
            if (tail % 9 == 0 && pandigital(tail) && pandigital(leading(lo, hi))) {
                System.out.println(n);
                return;
            }
        }
    }
}
