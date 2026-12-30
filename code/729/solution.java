class Solver {
    static double solve(int limit) {
        // Duval's enumeration, with 0 denoting the positive inverse.
        int[] word = new int[limit];
        int size = 1;
        // Consecutive Lyndon words often share a long prefix.
        double x = 0;
        double total = 0, error = 0;
        while (size > 0) {
            if (size > 1) {
                double old;
                do {
                    old = x;
                    for (int j = size - 1; j >= 0; --j) {
                        double root = Math.sqrt(x * x + 4);
                        x = (x + (word[j] == 0 ? root : -root)) * 0.5;
                    }
                } while (Math.abs(x - old) >= 1e-14);
                double term = 2 * size * x - error;
                double updated = total + term;
                error = (updated - total) - term;
                total = updated;
            }
            for (int i = size; i < limit; ++i) word[i] = word[i - size];
            size = limit;
            while (size > 0 && word[size - 1] == 1) --size;
            if (size > 0) word[size - 1] = 1;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.4f%n", solve(25));
    }
}
