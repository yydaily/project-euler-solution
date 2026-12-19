#include <iostream>
#include <vector>

long long solve(int n) {
    std::vector<long long> stack(64);
    int size = 0;
    long long total = 0, value = 0;
    for (int i = 0; i < n; i++) {
        total += value;
        long long current = value;
        value = (value*value+45)%1000000007;
        while (size >= 2 && stack[size-2] <= stack[size-1] && stack[size-1] >= current) {
            current += stack[size-2]-stack[size-1];
            size -= 2;
        }
        if (size == (int)stack.size()) stack.resize(2*size);
        stack[size++] = current;
    }

    // The largest value in the remaining valley is always an end.
    int left = 0, right = size-1;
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
