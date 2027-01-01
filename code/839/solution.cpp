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
    Int seed = 290797, twice = 0;
    for (int i = 0; i < n; ++i) {
        Int sum = seed, size = 1;
        while (!stack.empty() && stack.back().height*size > sum) {
            auto run = stack.back();
            stack.pop_back();
            twice += run.count*(run.height*size-sum);
            sum += run.height*run.count;
            size += run.count;
        }
        Int q = sum/size, rem = sum%size;
        twice += rem*(size-rem);
        push(q, size-rem);
        push(q+1, rem);
        seed = seed*seed%50515093;
    }
    return twice/2;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
