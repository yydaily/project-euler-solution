class Solver {
    public static void main(String[] args) {
        // Nine distinct primes are necessary, and replacing 23 by 29 already fails.
        long base = 1, phi = 1;
        for (int p : new int[]{2, 3, 5, 7, 11, 13, 17, 19, 23}) {
            base *= p;
            phi *= p - 1;
        }

        // For d = base * m with no new primes, m * gap must exceed 15499.
        long gap = 15499 * base - 94744 * phi;
        long multiplier = 15499 / gap + 1;
        System.out.println(base * multiplier);
    }
}
