class Solver {
    public static void main(String[] args) {
        long limit = 1000000000000L;
        long total = 0L;
        long sides = 3L;
        while (true) {
            long before = total;
            long k = 1L;
            long factor = Math.max(1L, sides - 4);
            while (true) {
                long root = 2 * (sides - 2) * k + 1;
                if (root > limit / root) {
                    break;
                }
                long other = (sides - 2) * k + 1;
                if (2 * limit / factor / factor / k < other) {
                    break;
                }
                total += root * root + factor * factor * k * other / 2;
                k += 1;
            }
            if (total == before) {
                break;
            }
            sides += 2;
        }
        System.out.println(total);
    }
}
