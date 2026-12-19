class Solver {
    static long solve(int n) {
        long[] stack = new long[64];
        int size = 0;
        long total = 0, value = 0;
        for (int i = 0; i < n; i++) {
            total += value;
            long current = value;
            value = (value*value+45)%1000000007;
            while (size >= 2 && stack[size-2] <= stack[size-1] && stack[size-1] >= current) {
                current += stack[size-2]-stack[size-1];
                size -= 2;
            }
            if (size == stack.length) stack = java.util.Arrays.copyOf(stack, 2*size);
            stack[size++] = current;
        }

        // The largest value in the remaining valley is always an end.
        int left = 0, right = size-1;
        long difference = 0, sign = 1;
        while (left <= right) {
            if (stack[left] >= stack[right]) difference += sign*stack[left++];
            else difference += sign*stack[right--];
            sign = -sign;
        }
        return (total+difference)/2;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
