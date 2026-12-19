import java.util.BitSet;

class Solver {
    static long solve(int limit) {
        // Index i represents 2*i + 1.
        BitSet composite = new BitSet(limit / 2);
        for (int p = 3; p*p < limit; p += 2)
            if (!composite.get(p/2))
                for (int i = p*p/2; i < limit/2; i += p) composite.set(i);

        long total = 0;
        for (int p = 5; p < limit; p += 2) {
            if (composite.get(p/2)) continue;
            // 8*S(p) = k*p - 3, with k = 3*p mod 8.
            total += ((3*p % 8)*p - 3) / 8;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
