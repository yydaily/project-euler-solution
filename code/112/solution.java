class Solver {
    static int bouncyEnd(int n) {
        int place = 1;
        while (place <= n / 10)
            place *= 10;
        int prev = n / place;
        boolean up = false, down = false;
        for (place /= 10; place > 0; place /= 10) {
            int digit = n / place % 10;
            up |= digit > prev;
            down |= digit < prev;
            if (up && down)
                return n - n % place + place - 1;
            prev = digit;
        }
        return 0;
    }

    public static void main(String[] args) {
        int n = 1, nonBouncy = 0;
        while (true) {
            int end = bouncyEnd(n);
            if (end == 0) {
                nonBouncy++;
                n++;
                continue;
            }
            // The non-bouncy count stays constant throughout [n, end].
            int target = 100 * nonBouncy;
            if (n <= target && target <= end) {
                System.out.println(target);
                return;
            }
            n = end + 1;
        }
    }
}
