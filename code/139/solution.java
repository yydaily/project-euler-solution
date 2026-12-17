class Solver {
    public static void main(String[] args) {
        final int limit = 100_000_000;
        // Primitive perimeters from (a+b)^2 - 2c^2 = -1.
        int previous = 2, perimeter = 12, total = 0;
        while (perimeter < limit) {
            total += (limit - 1) / perimeter;
            int next = 6 * perimeter - previous;
            previous = perimeter;
            perimeter = next;
        }
        System.out.println(total);
    }
}
