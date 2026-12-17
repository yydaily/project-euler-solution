class Solver {
    public static void main(String[] args) {
        final long limit = 1_000_000_000;
        // x^2 - 3y^2 = 4. The first nondegenerate solution gives sides 5, 5, 6.
        long x = 14, y = 8, total = 0;
        while (true) {
            int delta = x % 3 == 2 ? 1 : -1;
            long perimeter = x + 2 * delta;
            if (perimeter > limit)
                break;
            total += perimeter;
            long nextX = 2 * x + 3 * y;
            y = x + 2 * y;
            x = nextX;
        }
        System.out.println(total);
    }
}
