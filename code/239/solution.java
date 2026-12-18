class Solver {
    public static void main(String[] args) {
        // Fix three of the 25 primes. Inclusion-exclusion forbids the other 22.
        double term = (25 * 24 * 23 / 6) / (100.0 * 99 * 98);
        double probability = term;
        for (int j = 0; j < 22; ++j) {
            term *= -(22.0 - j) / ((j + 1) * (97 - j));
            probability += term;
        }
        System.out.printf(java.util.Locale.ROOT, "%.12f%n", probability);
    }
}
