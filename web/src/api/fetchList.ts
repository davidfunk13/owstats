import { z } from "zod";

import request from "@/api/request";

type Items<Item> = Item[];
type FetchList = <Item>(path: string, itemSchema: z.ZodType<Item>) => Promise<Items<Item>>;

const fetchList: FetchList = async (path, itemSchema) => {
  const response = await request(path);
  const listSchema = z.object({ data: z.array(itemSchema) });
  const list = listSchema.parse(await response.json());

  return list.data;
};

export default fetchList;
