class Solver {
    static int familySize(boolean[] composite, int base, int step, boolean leading) {
        int count = 0;
        for (int d = (leading ? 1 : 0); d <= 9; d++) {
            if (!composite[base + d * step]) {
                count++;
            }
        }
        return count;
    }

    public static void main(String[] args) {
        // A six-digit family exists, so covering all numbers up to six digits suffices.
        final int limit = 1_000_000;
        boolean[] composite = new boolean[limit];
        for (int p = 2; p * p < limit; p++) {
            if (!composite[p]) {
                for (int m = p * p; m < limit; m += p) {
                    composite[m] = true;
                }
            }
        }

        // Changing the units leaves at most four primes. Changing 1, 2, 4 or 5
        // positions gives at least three multiples of 3, so change exactly three.
        for (int p = 1001; p < limit; p += 2) {
            if (composite[p]) {
                continue;
            }
            for (int high = 1000; high <= p; high *= 10) {
                int digit = p / high % 10;
                if (digit > 2) { // The smallest member needs seven larger replacements.
                    continue;
                }
                for (int mid = 100; mid < high; mid *= 10) {
                    if (p / mid % 10 != digit) {
                        continue;
                    }
                    for (int low = 10; low < mid; low *= 10) {
                        if (p / low % 10 != digit) {
                            continue;
                        }

                        int step = high + mid + low;
                        int base = p - digit * step;
                        if (familySize(composite, base, step, p < 10 * high) == 8) {
                            System.out.println(p);
                            return;
                        }
                    }
                }
            }
        }
    }
}
