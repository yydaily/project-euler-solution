class Solver {
    public static long sumPrime(int limit) {
        if (limit <= 2) {
            return 0;
        }

        // Index i represents the odd number 2*i + 1.
        boolean[] composite = new boolean[limit / 2];
        for (int p = 3; (long) p * p < limit; p += 2) {
            if (composite[p / 2]) {
                continue;
            }
            for (int multiple = p * p; multiple < limit; multiple += 2 * p) {
                composite[multiple / 2] = true;
            }
        }

        long sum = 2;  // The only even prime.
        for (int p = 3; p < limit; p += 2) {
            if (!composite[p / 2]) {
                sum += p;
            }
        }
        return sum;
    }

    public static void main(String[] args) {
        System.out.println(sumPrime(2000000));
    }
}
