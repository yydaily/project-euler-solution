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
        long seed = 290797;
        for (int i = 0; i < n; ++i) {
            long sum = seed, size = 1;
            while (!stack.isEmpty() && stack.getLast().height > sum/size) {
                Run run = stack.removeLast();
                sum += run.height*run.count;
                size += run.count;
            }
            push(stack, sum/size, size-sum%size);
            push(stack, sum/size+1, sum%size);
            seed = seed*seed%50515093;
        }

        seed = 290797;
        long surplus = 0, moves = 0;
        for (Run run : stack) {
            for (long i = 0; i < run.count; ++i) {
                surplus += seed-run.height;
                moves += surplus;
                seed = seed*seed%50515093;
            }
        }
        return moves;
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000));
    }
}
