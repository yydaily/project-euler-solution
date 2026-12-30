class Solver {
    static class Stack {
        long[] data = new long[64];
        int size;

        void push(long current) {
            while (size >= 2 && data[size-2] <= data[size-1] && data[size-1] >= current) {
                current += data[size-2]-data[size-1];
                size -= 2;
            }
            if (size == data.length) data = java.util.Arrays.copyOf(data, 2*size);
            data[size++] = current;
        }
    }

    static long solve(int n) {
        Stack stack = new Stack(), block = new Stack();
        long total = 0, value = 0;
        for (int start = 0; start < n; ) {
            // Double the checkpoint until a complete period fits in one block.
            int end = start + Math.min(n-start, Math.max(1, start));
            long checkpoint = value, subtotal = 0;
            block.size = 0;
            int i = start;
            while (i < end) {
                subtotal += value;
                block.push(value);
                value = (value*value+45)%1000000007;
                i++;
                if (value == checkpoint) break;
            }
            int length = i-start;
            int copies = value == checkpoint ? (n-start)/length : 1;
            total += copies*subtotal;
            for (int j = 0; j < copies; j++)
                for (int k = 0; k < block.size; k++) stack.push(block.data[k]);
            start += copies*length;
        }

        // The largest value in the remaining valley is always an end.
        int left = 0, right = stack.size-1;
        long difference = 0, sign = 1;
        while (left <= right) {
            if (stack.data[left] >= stack.data[right]) difference += sign*stack.data[left++];
            else difference += sign*stack.data[right--];
            sign = -sign;
        }
        return (total+difference)/2;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
