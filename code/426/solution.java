class Solver {
    public static void main(String[] args) {
        int last = 10000000;
        int inf = 1000000000;
        int[] stack = new int[16];
        stack[0] = inf;
        int size = 1;
        long s = 290797, sum = 0;
        for (int i = 0; i <= last + 1; i++) {
            int x = i <= last ? (int) (s % 64) + 1 : inf;
            s = s * s % 50515093;
            // The stack is decreasing. Remove a valley and join its sides.
            while (size >= 2 && stack[size - 1] <= x) {
                int y = stack[--size];
                int left = stack[--size];
                sum += (long) y * y;
                x = left == inf || x == inf ? inf : left + x - y;
            }
            if (size == stack.length) stack = java.util.Arrays.copyOf(stack, 2 * size);
            stack[size++] = x;
        }
        System.out.println(sum);
    }
}
