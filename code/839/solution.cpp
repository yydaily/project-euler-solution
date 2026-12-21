#include <iostream>
#include <vector>
using Int = long long;
struct Run { Int height, count; };

Int solve(int n) {
    std::vector<Run> stack;
    auto push = [&](Int height, Int count) {
        if (!count) return;
        if (!stack.empty() && stack.back().height == height) stack.back().count += count;
        else stack.push_back({height, count});
    };
    Int seed = 290797;
    for (int i = 0; i < n; ++i) {
        Int sum = seed, size = 1;
        while (!stack.empty() && stack.back().height > sum/size) {
            auto run = stack.back();
            stack.pop_back();
            sum += run.height*run.count;
            size += run.count;
        }
        push(sum/size, size-sum%size);
        push(sum/size+1, sum%size);
        seed = seed*seed%50515093;
    }

    // Replay the input. Each prefix surplus crosses its right boundary.
    seed = 290797;
    Int surplus = 0, moves = 0;
    for (auto [height, count] : stack) {
        for (Int i = 0; i < count; ++i) {
            surplus += seed-height;
            moves += surplus;
            seed = seed*seed%50515093;
        }
    }
    return moves;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
