import java.util.ArrayDeque;
import java.util.Deque;
class Solver {
    static class Run {
        long height, count;

        Run(long height, long count) {
            this.height = height;
            this.count = count;
        }
    }

    static void push(Deque<Run> stack, long height, long count) {
        if (count == 0) return;
        if (!stack.isEmpty() && stack.getLast().height == height) stack.getLast().count += count;
        else stack.addLast(new Run(height, count));
    }

    static long solve(int n) {
        Deque<Run> stack = new ArrayDeque<>();
        long seed = 290797, twice = 0;
        for (int i = 0; i < n; ++i) {
            long sum = seed, size = 1;
            while (!stack.isEmpty() && stack.getLast().height*size > sum) {
                Run run = stack.removeLast();
                twice += run.count*(run.height*size-sum);
                sum += run.height*run.count;
                size += run.count;
            }
            long q = sum/size, rem = sum%size;
            twice += rem*(size-rem);
            push(stack, q, size-rem);
            push(stack, q+1, rem);
            seed = seed*seed%50515093;
        }
        return twice/2;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
