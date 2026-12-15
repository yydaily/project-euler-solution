class Solver {
    private static int gcd(int a, int b) {
        while (b != 0) {
            int remainder = a % b;
            a = b;
            b = remainder;
        }
        return a;
    }

    public static void main(String[] args) {
        final int limit = 1000;
        int[] counts = new int[limit + 1];

        // Euclid's formula gives perimeter 2m(m+n). Coprime m > n of
        // opposite parity generate each primitive right triangle once.
        for (int m = 2; 2 * m * (m + 1) <= limit; m++) {
            for (int n = 1 + m % 2; n < m; n += 2) {
                int perimeter = 2 * m * (m + n);
                if (perimeter > limit) {
                    break;
                }
                if (gcd(m, n) != 1) {
                    continue;
                }

                // Scaling all three sides scales the perimeter by the same factor.
                for (int p = perimeter; p <= limit; p += perimeter) {
                    counts[p]++;
                }
            }
        }

        int best = 0;
        for (int p = 1; p <= limit; p++) {
            if (counts[p] > counts[best]) {
                best = p;
            }
        }
        System.out.println(best);
    }
}
