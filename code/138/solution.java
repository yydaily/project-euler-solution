class Solver {
    public static void main(String[] args) {
        // L = 1 has zero base, so start the sum at L = 17.
        long previous = 1, current = 17, total = current;
        for (int i = 2; i <= 12; i++) {
            long next = 18 * current - previous;
            previous = current;
            current = next;
            total += current;
        }
        System.out.println(total);
    }
}
