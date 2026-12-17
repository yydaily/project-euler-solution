class Solver {
    public static void main(String[] args) {
        final int rows = 1_000_000_000;
        int place = 1;
        while (place <= rows / 7)
            place *= 7;

        // total covers smaller prefixes, weight tracks the equal prefix.
        long total = 0, weight = 1;
        for (; place > 0; place /= 7) {
            int digit = rows / place % 7;
            total = total * 28 + weight * digit * (digit + 1) / 2;
            weight *= digit + 1;
        }
        System.out.println(total);
    }
}
