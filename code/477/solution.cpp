#include <algorithm>
#include <iostream>
#include <vector>

static void push(std::vector<long long>& stack, long long current) {
    while (stack.size() >= 2 && stack[stack.size()-2] <= stack.back() && stack.back() >= current) {
        current += stack[stack.size()-2] - stack.back();
        stack.pop_back();
        stack.pop_back();
    }
    stack.push_back(current);
}

long long solve(int n) {
    std::vector<long long> stack, block;
    long long total = 0, value = 0;
    for (int start = 0; start < n; ) {
        // Double the checkpoint until a complete period fits in one block.
        int end = start + std::min(n-start, std::max(1, start));
        long long checkpoint = value, subtotal = 0;
        block.clear();
        int i = start;
        while (i < end) {
            subtotal += value;
            push(block, value);
            value = (value*value+45)%1000000007;
            i++;
            if (value == checkpoint) break;
        }
        int length = i-start;
        int copies = value == checkpoint ? (n-start)/length : 1;
        total += copies*subtotal;
        for (int j = 0; j < copies; j++)
            for (long long x : block) push(stack, x);
        start += copies*length;
    }

    // The largest value in the remaining valley is always an end.
    int left = 0, right = (int)stack.size()-1;
    long long difference = 0, sign = 1;
    while (left <= right) {
        if (stack[left] >= stack[right]) difference += sign*stack[left++];
        else difference += sign*stack[right--];
        sign = -sign;
    }
    return (total+difference)/2;
}

int main() {
    std::cout << solve(100000000) << '\n';
}
